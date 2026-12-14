package actions

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// ToyDetails is what a shop's product page says about a toy, as far as it can be read.
type ToyDetails struct {
	Name     string `json:"name"`
	Brand    string `json:"brand"`
	Kind     string `json:"kind"`
	Material string `json:"material"`
	Image    string `json:"image"`
	URL      string `json:"url"`
	// PriceCents is zero when the page doesn't state a price.
	PriceCents int    `json:"price_cents"`
	Currency   string `json:"currency"`
	// Notice explains a page that couldn't be read, when the details come from the link alone.
	Notice string `json:"notice,omitempty"`
}

// LookUpToy reads a product page's structured data (schema.org Product, then Open Graph tags)
// and guesses the type and material from its name and description.
// A shop that won't share its page still gets a name, from the link itself.
func LookUpToy(ctx context.Context, page *url.URL) (ToyDetails, error) {
	shop := strings.TrimPrefix(strings.ToLower(page.Hostname()), "www.")
	body, _, err := fetch(ctx, page.String(), pageLimit)
	if err != nil {
		slog.WarnContext(ctx, "toy page unreadable", "shop", shop, "error", err)
		details := toyFromLink(page)
		details.Notice = shop + " wouldn't let Velvet read that page, so only the name from the link is filled in. Add a photo and the rest by hand."
		return details, nil
	}
	details := readToyPage(page, body)
	if details.Name == "" {
		slog.WarnContext(ctx, "toy page has no product details", "shop", shop, "start", fmt.Sprintf("%.200s", strings.Join(strings.Fields(string(body)), " ")))
		fromLink := toyFromLink(page)
		fromLink.Image = firstOf(details.Image, fromLink.Image)
		fromLink.Notice = shop + " didn't describe the product on that page, so only the name from the link is filled in."
		return fromLink, nil
	}

	return details, nil
}

var (
	productCode = regexp.MustCompile(`(?i)^([a-z]{0,3}\d+|p|product|products|dp|item)$`)
	slugWords   = regexp.MustCompile(`[-_+]+`)
)

// toyFromLink names a toy from its product link, such as
// /sex-toys/vibrators/rose-wand-vibrator/a12345.html, skipping product codes.
func toyFromLink(page *url.URL) ToyDetails {
	details := ToyDetails{URL: page.String()}
	segments := strings.Split(strings.Trim(page.Path, "/"), "/")
	for i := len(segments) - 1; i >= 0; i-- {
		slug := strings.TrimSuffix(segments[i], path.Ext(segments[i]))
		if slug == "" || productCode.MatchString(slug) {
			continue
		}
		slug, _ = url.PathUnescape(slug)
		words := strings.Fields(slugWords.ReplaceAllString(slug, " "))
		for j, word := range words {
			words[j] = strings.ToUpper(word[:1]) + word[1:]
		}
		details.Name = strings.Join(words, " ")
		break
	}
	details.Kind = kindOf(details.Name)
	details.Material = materialOf(details.Name)

	return details
}

func readToyPage(page *url.URL, body []byte) ToyDetails {
	details := ToyDetails{URL: page.String()}

	meta := map[string]string{}
	var products []map[string]any
	inJSON := false
	tokens := html.NewTokenizer(strings.NewReader(string(body)))
	for {
		kind := tokens.Next()
		if kind == html.ErrorToken {
			break
		}
		token := tokens.Token()
		switch {
		case kind == html.StartTagToken && token.Data == "script":
			inJSON = false
			for _, attr := range token.Attr {
				if attr.Key == "type" && attr.Val == "application/ld+json" {
					inJSON = true
				}
			}
		case kind == html.EndTagToken && token.Data == "script":
			inJSON = false
		case kind == html.TextToken && inJSON:
			var data any
			if json.Unmarshal([]byte(token.Data), &data) == nil {
				products = append(products, findProducts(data)...)
			}
		case (kind == html.StartTagToken || kind == html.SelfClosingTagToken) && token.Data == "meta":
			key, content := "", ""
			for _, attr := range token.Attr {
				switch attr.Key {
				case "property", "name":
					key = strings.ToLower(attr.Val)
				case "content":
					content = attr.Val
				}
			}
			if key != "" && meta[key] == "" {
				meta[key] = strings.TrimSpace(content)
			}
		}
	}

	description := meta["og:description"]
	if len(products) > 0 {
		product := products[0]
		details.Name = text(product["name"])
		details.Brand = text(product["brand"])
		details.Image = text(product["image"])
		description = firstOf(text(product["description"]), description)
		details.Material = materialOf(text(product["material"]))
		details.PriceCents, details.Currency = offerPrice(product["offers"])
	}
	if details.PriceCents == 0 {
		details.PriceCents = cents(firstOf(meta["product:price:amount"], meta["og:price:amount"]))
		details.Currency = firstOf(meta["product:price:currency"], meta["og:price:currency"])
	}
	details.Name = firstOf(details.Name, meta["og:title"])
	details.Brand = firstOf(details.Brand, meta["product:brand"], meta["og:brand"])
	details.Image = resolve(page, firstOf(details.Image, meta["og:image:secure_url"], meta["og:image"]))
	details.Kind = firstOf(kindOf(details.Name), kindOf(description))
	if details.Material == "" {
		details.Material = materialOf(details.Name + " " + description)
	}

	return details
}

// findProducts digs schema.org Product objects out of JSON-LD, which may nest them in arrays or an @graph.
func findProducts(data any) []map[string]any {
	switch value := data.(type) {
	case []any:
		var found []map[string]any
		for _, item := range value {
			found = append(found, findProducts(item)...)
		}
		return found
	case map[string]any:
		if graph, ok := value["@graph"]; ok {
			return findProducts(graph)
		}
		kind := strings.ToLower(text(value["@type"]))
		if kind == "product" || kind == "productgroup" {
			return []map[string]any{value}
		}
	}

	return nil
}

// text reads a JSON-LD value that may be a string, a list of strings or an object with a name or url.
func text(value any) string {
	switch v := value.(type) {
	case string:
		return strings.TrimSpace(html.UnescapeString(v))
	case []any:
		if len(v) > 0 {
			return text(v[0])
		}
	case map[string]any:
		return firstOf(text(v["name"]), text(v["url"]), text(v["contentUrl"]))
	}

	return ""
}

var (
	toyKindWords = []struct {
		kind  string
		words *regexp.Regexp
	}{
		{"ring", regexp.MustCompile(`(?i)\b(cock|penis|c-)\s?ring`)},
		{"wand", regexp.MustCompile(`(?i)\bwand\b`)},
		{"plug", regexp.MustCompile(`(?i)\b(butt|anal)?\s?plug`)},
		{"stroker", regexp.MustCompile(`(?i)\b(stroker|masturbator|sleeve)\b`)},
		{"restraints", regexp.MustCompile(`(?i)\b(cuffs?|restraints?|bondage|ties|rope|collar)\b`)},
		{"impact", regexp.MustCompile(`(?i)\b(paddle|flogger|whip|crop|spank)`)},
		{"lingerie", regexp.MustCompile(`(?i)\b(lingerie|bodysuit|teddy|babydoll|bra|panty|panties|stockings|corset|chemise)\b`)},
		{"dildo", regexp.MustCompile(`(?i)\bdildo`)},
		{"vibrator", regexp.MustCompile(`(?i)\b(vibrator|vibe|bullet|massager|rabbit|clitoral|suction)\b`)},
	}
	toyMaterialWords = []struct {
		material string
		words    *regexp.Regexp
	}{
		{"silicone", regexp.MustCompile(`(?i)silicone`)},
		{"glass", regexp.MustCompile(`(?i)\b(glass|borosilicate)\b`)},
		{"steel", regexp.MustCompile(`(?i)\b(stainless steel|steel|metal|aluminium|aluminum)\b`)},
		{"tpe", regexp.MustCompile(`(?i)\b(tpe|tpr|jelly|cyberskin|pvc)\b`)},
		{"abs", regexp.MustCompile(`(?i)\babs\b`)},
		{"leather", regexp.MustCompile(`(?i)leather`)},
		{"fabric", regexp.MustCompile(`(?i)\b(lace|satin|silk|mesh|cotton|polyester|nylon|spandex)\b`)},
	}
)

// kindOf trusts the product name first, since descriptions often mention other kinds of toys.
func kindOf(name string) string {
	for _, entry := range toyKindWords {
		if entry.words.MatchString(name) {
			return entry.kind
		}
	}

	return ""
}

func materialOf(text string) string {
	for _, entry := range toyMaterialWords {
		if entry.words.MatchString(text) {
			return entry.material
		}
	}

	return ""
}

// offerPrice reads the lowest price from schema.org offers: one Offer, a list, or an AggregateOffer.
func offerPrice(offers any) (int, string) {
	switch value := offers.(type) {
	case []any:
		best, currency := 0, ""
		for _, offer := range value {
			price, cur := offerPrice(offer)
			if price > 0 && (best == 0 || price < best) {
				best, currency = price, cur
			}
		}
		return best, currency
	case map[string]any:
		price := cents(firstOf(scalar(value["price"]), scalar(value["lowPrice"])))
		if price == 0 {
			if spec, ok := value["priceSpecification"].(map[string]any); ok {
				return cents(scalar(spec["price"])), text(spec["priceCurrency"])
			}
		}
		return price, text(value["priceCurrency"])
	}

	return 0, ""
}

func scalar(value any) string {
	switch v := value.(type) {
	case float64:
		return strconv.FormatFloat(v, 'f', 2, 64)
	case string:
		return v
	}

	return ""
}

// cents turns "49.99", "$1,049.00" or "49,99" into a whole number of cents.
func cents(amount string) int {
	amount = strings.Map(func(r rune) rune {
		if (r >= '0' && r <= '9') || r == '.' || r == ',' {
			return r
		}
		return -1
	}, amount)
	if i := strings.LastIndexAny(amount, ".,"); i >= 0 && len(amount)-i-1 == 2 {
		amount = strings.NewReplacer(".", "", ",", "").Replace(amount[:i]) + "." + amount[i+1:]
	} else {
		amount = strings.NewReplacer(".", "", ",", "").Replace(amount)
	}
	value, err := strconv.ParseFloat(amount, 64)
	if err != nil || value <= 0 {
		return 0
	}

	return int(math.Round(value * 100))
}
