package routes

import (
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/apitokens"
	"app/handlers/bookmarks"
	"app/handlers/bookmarkthumbnails"
	"app/handlers/collectionitems"
	"app/handlers/collections"
	"app/handlers/collectionshares"
	"app/handlers/creators"
	"app/handlers/dashboard"
	"app/handlers/datenights"
	"app/handlers/diary"
	"app/handlers/diarylocks"
	"app/handlers/diarypins"
	"app/handlers/duplicatedismissals"
	"app/handlers/duplicateresolutions"
	"app/handlers/duplicates"
	"app/handlers/exactduplicateresolutions"
	"app/handlers/explore"
	"app/handlers/exploremarks"
	"app/handlers/failedjobs"
	"app/handlers/favorites"
	"app/handlers/following"
	"app/handlers/games"
	"app/handlers/home"
	"app/handlers/libraries"
	"app/handlers/libraryfolders"
	"app/handlers/librarylocations"
	"app/handlers/libraryscans"
	"app/handlers/listitems"
	"app/handlers/lists"
	"app/handlers/manage"
	"app/handlers/media"
	"app/handlers/mediabatch"
	"app/handlers/mediafiles"
	"app/handlers/mediaidentifications"
	"app/handlers/mediathumbnails"
	"app/handlers/passwords"
	"app/handlers/pendinguploads"
	"app/handlers/processing"
	"app/handlers/processingretries"
	"app/handlers/promptcards"
	"app/handlers/queuedjobs"
	"app/handlers/redgifs"
	"app/handlers/redgifsclips"
	"app/handlers/redgifsclipsaves"
	"app/handlers/redgifsdiscover"
	"app/handlers/redgifsfollows"
	"app/handlers/redgifsimages"
	"app/handlers/redgifssaves"
	"app/handlers/redgifsthumbnails"
	"app/handlers/redgifsvideos"
	"app/handlers/reel"
	"app/handlers/restorations"
	"app/handlers/roulette"
	"app/handlers/roulettespins"
	"app/handlers/selfcheckreminders"
	"app/handlers/selfchecks"
	"app/handlers/sessions"
	"app/handlers/setup"
	"app/handlers/studios"
	"app/handlers/suggestions"
	"app/handlers/tags"
	"app/handlers/together"
	"app/handlers/toylookups"
	"app/handlers/toyphotos"
	"app/handlers/toys"
	"app/handlers/toyuses"
	"app/handlers/trash"
	"app/handlers/trashdeletions"
	"app/handlers/uploadchunks"
	"app/handlers/uploads"
	"app/handlers/uploadshortcuts"
	"app/handlers/users"
	"app/handlers/wellbeing"
	"app/handlers/whisparr"
	"app/handlers/whisparrfeeds"
	"app/handlers/whisparrrequests"
	"app/handlers/wishanswers"
	"app/handlers/wishes"
	"app/handlers/wishmatches"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/setup", setup.Create).Name("setup")
		route.Post("/setup", setup.Store)
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", dashboard.Show).Name("home")
		route.Get("/library", home.Show).Name("library")
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/account/password", passwords.Edit).Name("password.edit")
		route.Put("/account/password", passwords.Update)
		route.Get("/account/tokens", apitokens.Index).Name("tokens.index")
		route.Post("/account/tokens", apitokens.Store)
		route.Delete("/account/tokens/{token}", apitokens.Destroy)

		route.Get("/users", users.Index).Name("users.index")
		route.Get("/users/create", users.Create).Name("users.create")
		route.Post("/users", users.Store)
		route.Delete("/users/{user}", users.Destroy).Name("users.destroy")

		route.Get("/manage", manage.Index).Name("manage.index")
		route.Get("/processing", processing.Index).Name("processing.index")
		route.Get("/whisparr", whisparr.Show).Name("whisparr.show")
		route.Put("/whisparr", whisparr.Update)
		route.Post("/whisparr/requests", whisparrrequests.Store)
		route.Post("/whisparr/feeds", whisparrfeeds.Store)
		route.Delete("/whisparr/feeds/{feed}", whisparrfeeds.Destroy)
		route.Post("/processing/retries", processingretries.Store)
		route.Delete("/processing/jobs/{job}", queuedjobs.Destroy)
		route.Post("/processing/failed-jobs/{job}/retries", failedjobs.Store)
		route.Delete("/processing/failed-jobs/{job}", failedjobs.Destroy)
		route.Get("/libraries", libraries.Index).Name("libraries.index")
		route.Get("/libraries/create", libraries.Create).Name("libraries.create")
		route.Post("/libraries", libraries.Store)
		route.Post("/libraries/folders", libraryfolders.Store).Name("libraries.folders.store")
		route.Put("/libraries/{library}", libraries.Update).Name("libraries.update")
		route.Delete("/libraries/{library}", libraries.Destroy).Name("libraries.destroy")
		route.Post("/libraries/{library}/locations", librarylocations.Store).Name("libraries.locations.store")
		route.Delete("/libraries/{library}/locations/{location}", librarylocations.Destroy)
		route.Post("/libraries/{library}/scans", libraryscans.Store).Name("libraries.scans.store")

		route.Get("/uploads/create", uploads.Create).Name("uploads.create")
		route.Get("/uploads/shortcut", uploadshortcuts.Show).Name("uploads.shortcut")
		route.Post("/uploads/shortcut", uploadshortcuts.Store)
		// One file per request, so phone videos of a few gigabytes upload with progress and no timeout.
		route.Post("/uploads", uploads.Store).Name("uploads.store").
			Limits(web.Limits{Uploads: 20 << 30, Files: 1}).
			Timeout(time.Hour)
		// The upload page sends files in small pieces, so no single request outlasts a proxy's timeout
		// and a dropped connection only costs the piece in flight.
		route.Post("/uploads/pending", pendinguploads.Store).Name("uploads.pending.store")
		route.Post("/uploads/pending/{upload}/chunks", uploadchunks.Store).Name("uploads.chunks.store").
			Limits(web.Limits{Uploads: 8 << 20, Files: 1}).
			Timeout(5 * time.Minute)

		route.Get("/creators", creators.Index).Name("creators.index")
		route.Get("/creators/{creator}", creators.Show).Name("creators.show")
		route.Get("/studios", studios.Index).Name("studios.index")
		route.Get("/studios/{studio}", studios.Show).Name("studios.show")
		route.Get("/tags", tags.Index).Name("tags.index")
		route.Get("/tags/{tag}", tags.Show).Name("tags.show")

		route.Get("/collections", collections.Index).Name("collections.index")
		route.Post("/collections", collections.Store).Name("collections.store")
		route.Get("/collections/{collection}", collections.Show).Name("collections.show")
		route.Put("/collections/{collection}", collections.Update).Name("collections.update")
		route.Delete("/collections/{collection}", collections.Destroy).Name("collections.destroy")
		route.Post("/collections/{collection}/items", collectionitems.Store).Name("collections.items.store")
		route.Delete("/collections/{collection}/items/{item}", collectionitems.Destroy).Name("collections.items.destroy")
		route.Put("/collections/{collection}/shares", collectionshares.Update).Name("collections.shares.update")

		route.Get("/together", together.Index).Name("together.index")
		route.Get("/together/wellbeing", wellbeing.Index).Name("wellbeing.index")
		route.Get("/together/wellbeing/{kind}", wellbeing.Show).Name("wellbeing.show")
		route.Post("/together/wellbeing/{kind}/checks", selfchecks.Store)
		route.Delete("/together/wellbeing/checks/{check}", selfchecks.Destroy)
		route.Put("/together/wellbeing/{kind}/reminder", selfcheckreminders.Update)
		route.Get("/together/explore", explore.Index).Name("explore.index")
		route.Get("/together/explore/{slug}", explore.Show).Name("explore.show")
		route.Put("/together/explore/{slug}/marks", exploremarks.Update)
		route.Get("/together/diary/unlock", diarylocks.Show).Name("diary.unlock")
		route.Post("/together/diary/unlock", diarylocks.Store)
		route.Post("/together/diary/lock", diarylocks.Destroy)
		route.Get("/together/diary/pin", diarypins.Edit).Name("diary.pin")
		route.Put("/together/diary/pin", diarypins.Update)
		route.Delete("/together/diary/pin", diarypins.Destroy)
		route.Middleware(web.MiddlewareFunc(actions.RequireDiaryUnlock)).Group(func(route *routing.Router) {
			route.Get("/together/diary", diary.Index).Name("diary.index")
			route.Get("/together/diary/create", diary.Create).Name("diary.create")
			route.Post("/together/diary", diary.Store).Name("diary.store")
			route.Get("/together/diary/{entry}", diary.Show).Name("diary.show")
			route.Get("/together/diary/{entry}/edit", diary.Edit).Name("diary.edit")
			route.Put("/together/diary/{entry}", diary.Update).Name("diary.update")
			route.Delete("/together/diary/{entry}", diary.Destroy).Name("diary.destroy")
		})
		route.Get("/together/games", games.Index).Name("games.index")
		route.Get("/together/games/dice", games.Dice).Name("games.dice")
		route.Get("/together/games/cards", promptcards.Index).Name("cards.index")
		route.Post("/together/games/cards", promptcards.Store).Name("cards.store")
		route.Delete("/together/games/cards/{card}", promptcards.Destroy).Name("cards.destroy")
		route.Get("/together/dates", datenights.Index).Name("datenights.index")
		route.Get("/together/dates/create", datenights.Create).Name("datenights.create")
		route.Post("/together/dates", datenights.Store).Name("datenights.store")
		route.Get("/together/dates/{night}", datenights.Show).Name("datenights.show")
		route.Get("/together/dates/{night}/edit", datenights.Edit).Name("datenights.edit")
		route.Put("/together/dates/{night}", datenights.Update).Name("datenights.update")
		route.Delete("/together/dates/{night}", datenights.Destroy).Name("datenights.destroy")
		route.Get("/together/games/wishes", wishes.Index).Name("wishes.index")
		route.Post("/together/games/wishes", wishes.Store).Name("wishes.store")
		route.Delete("/together/games/wishes/{wish}", wishes.Destroy).Name("wishes.destroy")
		route.Post("/together/games/wishes/answers", wishanswers.Store).Name("wishes.answers.store")
		route.Get("/together/games/wishes/matches", wishmatches.Index).Name("wishes.matches")
		route.Get("/together/toys", toys.Index).Name("toys.index")
		route.Get("/together/toys/create", toys.Create).Name("toys.create")
		route.Get("/together/toys/lookup", toylookups.Index).Name("toys.lookup")
		route.Post("/together/toys", toys.Store).Name("toys.store")
		route.Get("/together/toys/{toy}", toys.Show).Name("toys.show")
		route.Get("/together/toys/{toy}/edit", toys.Edit).Name("toys.edit")
		route.Post("/together/toys/{toy}", toys.Update).Name("toys.update")
		route.Delete("/together/toys/{toy}", toys.Destroy).Name("toys.destroy")
		route.Get("/together/toys/{toy}/photo", toyphotos.Show).Name("toys.photo")
		route.Post("/together/toys/{toy}/uses", toyuses.Store).Name("toys.uses.store")
		route.Get("/lists", lists.Index).Name("lists.index")
		route.Post("/lists", lists.Store).Name("lists.store")
		route.Get("/lists/{list}", lists.Show).Name("lists.show")
		route.Put("/lists/{list}", lists.Update).Name("lists.update")
		route.Delete("/lists/{list}", lists.Destroy).Name("lists.destroy")
		route.Post("/lists/{list}/items", listitems.Store).Name("lists.items.store")
		route.Delete("/lists/{list}/items/{item}", listitems.Destroy).Name("lists.items.destroy")

		route.Post("/media/{item}/favorite", favorites.Store).Name("media.favorite.store")
		route.Delete("/media/{item}/favorite", favorites.Destroy).Name("media.favorite.destroy")
		route.Put("/media/batch", mediabatch.Update).Name("media.batch.update")
		route.Put("/media/{item}", media.Update).Name("media.update")
		route.Post("/media/{item}/identification", mediaidentifications.Store)
		route.Get("/suggestions", suggestions.Index).Name("suggestions.index")

		route.Get("/duplicates", duplicates.Index).Name("duplicates.index")
		route.Post("/duplicates/resolutions", duplicateresolutions.Store).Name("duplicates.resolutions.store")
		route.Post("/duplicates/dismissals", duplicatedismissals.Store).Name("duplicates.dismissals.store")
		route.Post("/duplicates/exact-resolutions", exactduplicateresolutions.Store).Name("duplicates.exact-resolutions.store")

		route.Get("/trash", trash.Index).Name("trash.index")
		route.Post("/trash", trash.Store).Name("trash.store")
		route.Post("/trash/deletions", trashdeletions.Store).Name("trash.deletions.store")
		route.Post("/trash/restorations", restorations.Store).Name("trash.restorations.store")

		route.Get("/media/{item}", media.Show).Name("media.show")
		route.Get("/media/{item}/file", mediafiles.Show).Name("media.file")
		route.Get("/reel", reel.Index).Name("reel")
		route.Get("/roulette", roulette.Show).Name("roulette.show")
		route.Post("/roulette", roulette.Store)
		route.Get("/roulette/spin", roulettespins.Show).Name("roulette.spin")
		route.Get("/bookmarks", bookmarks.Index).Name("bookmarks.index")
		route.Post("/bookmarks", bookmarks.Store).Name("bookmarks.store")
		route.Get("/bookmarks/{bookmark}", bookmarks.Show).Name("bookmarks.show")
		route.Put("/bookmarks/{bookmark}", bookmarks.Update).Name("bookmarks.update")
		route.Delete("/bookmarks/{bookmark}", bookmarks.Destroy).Name("bookmarks.destroy")
		route.Get("/bookmarks/{bookmark}/thumbnail", bookmarkthumbnails.Show).Name("bookmarks.thumbnail")
		route.Get("/media/{item}/thumbnail", mediathumbnails.Show).Name("media.thumbnail")
		route.Get("/following", following.Index).Name("following.index")
		route.Get("/following/reel", following.Reel).Name("following.reel")
		route.Get("/following/discover", redgifsdiscover.Index).Name("following.discover")
		route.Get("/following/discover/images", redgifsimages.Show)
		route.Get("/following/discover/gifs/{gif}/video", redgifsclips.Show)
		route.Post("/following/discover/gifs/{gif}/save", redgifsclipsaves.Store)
		route.Get("/following/discover/{kind}/{name}", redgifsdiscover.Show).Name("following.peek")
		route.Post("/following/follows", redgifsfollows.Store)
		route.Put("/following/follows/{follow}", redgifsfollows.Update)
		route.Delete("/following/follows/{follow}", redgifsfollows.Destroy)
		route.Get("/following/posts/{post}", following.Show).Name("following.show")
		route.Get("/following/posts/{post}/video", redgifsvideos.Show)
		route.Get("/following/posts/{post}/thumbnail", redgifsthumbnails.Show)
		route.Post("/following/posts/{post}/save", redgifssaves.Store)
		route.Get("/redgifs", redgifs.Show).Name("redgifs.show")
		route.Put("/redgifs", redgifs.Update)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
