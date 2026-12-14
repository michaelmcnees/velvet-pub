package feature_test

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/models"
)

const productPage = `<html><head>
<meta property="og:title" content="Rose Wand | Shop">
<script type="application/ld+json">{"@context":"https://schema.org","@graph":[
  {"@type":"BreadcrumbList"},
  {"@type":"Product","name":"Rose Rechargeable Wand Massager","brand":{"@type":"Brand","name":"Lumi&#232;re"},
   "image":["/img/rose-wand.jpg"],"description":"A powerful wand in body-safe silicone with 10 vibration modes."}
]}</script>
</head><body></body></html>`

func TestToyLinksFillInTheForm(t *testing.T) {
	c := newCatalogue(t)
	root := t.TempDir()
	writePhoto(t, filepath.Join(root, "wand.jpg"), 40)
	photo, err := os.ReadFile(filepath.Join(root, "wand.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	httpclienttest.New(c.client).
		Respond("shop.example.com/products/*", httpclienttest.Text(productPage).WithHeader("Content-Type", "text/html")).
		Respond("shop.example.com/img/*", httpclienttest.Text("").WithBody(photo).WithHeader("Content-Type", "image/jpeg")).
		PreventStrayRequests()

	c.client.ActingAs(&c.user).GetJSON("/together/toys/lookup?url="+url.QueryEscape("https://shop.example.com/products/rose-wand")).
		AssertOK().
		AssertJSONPath("name", "Rose Rechargeable Wand Massager").
		AssertJSONPath("brand", "Lumière").
		AssertJSONPath("kind", "wand").
		AssertJSONPath("material", "silicone").
		AssertJSONPath("image", "https://shop.example.com/img/rose-wand.jpg")

	c.client.ActingAs(&c.user).GetJSON("/together/toys/lookup?url=" + url.QueryEscape("http://192.168.1.5/admin")).AssertUnprocessable()

	c.client.WithoutRedirects().ActingAs(&c.user).Post("/together/toys", url.Values{
		"name": {"Rose wand"}, "kind": {"wand"}, "photo_url": {"https://shop.example.com/img/rose-wand.jpg"},
	}).AssertFound()
	toy, err := model.Query[models.Toy]().First(c.client.Context())
	if err != nil || toy.PhotoPath == nil {
		t.Fatalf("toy = %+v, %v", toy, err)
	}
}

func TestShopsThatRefuseStillNameTheToyFromTheLink(t *testing.T) {
	c := newCatalogue(t)
	httpclienttest.New(c.client).
		Respond("www.lovehoney.example/*", httpclienttest.Text("<html><title>Access Denied</title></html>").WithStatus(403)).
		Respond("shy.example.com/*", httpclienttest.Text("<html><title>Just a moment...</title></html>").WithHeader("Content-Type", "text/html")).
		PreventStrayRequests()

	c.client.ActingAs(&c.user).GetJSON("/together/toys/lookup?url="+url.QueryEscape("https://www.lovehoney.example/sex-toys/vibrators/rose-silicone-rabbit-vibrator/a12345.html")).
		AssertOK().
		AssertJSONPath("name", "Rose Silicone Rabbit Vibrator").
		AssertJSONPath("kind", "vibrator").
		AssertJSONPath("material", "silicone").
		AssertJSONPath("notice", "lovehoney.example wouldn't let Velvet read that page, so only the name from the link is filled in. Add a photo and the rest by hand.")

	c.client.ActingAs(&c.user).GetJSON("/together/toys/lookup?url="+url.QueryEscape("https://shy.example.com/products/glass-wand")).
		AssertOK().
		AssertJSONPath("name", "Glass Wand").
		AssertJSONPath("material", "glass")
}
