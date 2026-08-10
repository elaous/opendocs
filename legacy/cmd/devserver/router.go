package main

import (
	"net/http"
	"sync"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/secure"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"github.com/elaous/gojiberry/gox"

	"github.com/elaous/opendocs/legacy/ondesign"
)

// perClientRateLimit returns Gin middleware rejecting a client (by
// remote IP) with 429 once it exceeds a token-bucket refilling at rps
// requests/second with the given burst -- Gin ships no rate limiter of
// its own, so this is wired by hand, the same approach
// gojiberry/examples/gin-ssr-demo uses.
func perClientRateLimit(rps float64, burst int) gin.HandlerFunc {
	var mu sync.Mutex
	limiters := make(map[string]*rate.Limiter)

	limiterFor := func(clientIP string) *rate.Limiter {
		mu.Lock()
		defer mu.Unlock()
		l, ok := limiters[clientIP]
		if !ok {
			l = rate.NewLimiter(rate.Limit(rps), burst)
			limiters[clientIP] = l
		}
		return l
	}

	return func(c *gin.Context) {
		if !limiterFor(c.ClientIP()).Allow() {
			c.AbortWithStatus(http.StatusTooManyRequests)
			return
		}
		c.Next()
	}
}

// newRouter builds the Gin engine cmd/devserver serves: the same
// secure-headers/CORS/rate-limit middleware stack as
// gojiberry/examples/gin-ssr-demo, fronting the two routes that mirror
// ondesign/api.go's Encore raw handlers one-for-one (Home, ViewChapter)
// -- both call the identical Store methods and gox pages, so the
// routing layer is the only thing that differs between this dev server
// and a real Encore deployment.
func newRouter(store *ondesign.Store) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	r.Use(secure.New(secure.Config{
		FrameDeny:             true,
		ContentTypeNosniff:    true,
		BrowserXssFilter:      true,
		ContentSecurityPolicy: "default-src 'self'",
		ReferrerPolicy:        "strict-origin-when-cross-origin",
		STSSeconds:            31536000,
		STSIncludeSubdomains:  true,
	}))

	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{"https://trusted.example"},
		AllowMethods: []string{"GET"},
		AllowHeaders: []string{"Origin", "Content-Type"},
	}))

	r.Use(perClientRateLimit(10, 20))

	r.GET("/", func(c *gin.Context) {
		if err := store.SeedIfEmpty(c.Request.Context()); err != nil {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		records, err := store.ListChapters(c.Request.Context())
		if err != nil {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		summaries := make([]ondesign.ChapterSummary, len(records))
		for i, rec := range records {
			summaries[i] = ondesign.ChapterSummary{ID: rec.ID, Title: rec.Title}
		}
		c.Header("Content-Type", "text/html; charset=utf-8")
		if err := gox.Render(c.Writer, ondesign.HomePage(ondesign.HomePageProps{Chapters: summaries})); err != nil {
			c.AbortWithStatus(http.StatusInternalServerError)
		}
	})

	r.GET("/chapters/:id", func(c *gin.Context) {
		id := c.Param("id")
		chapter, err := store.GetChapter(c.Request.Context(), id)
		if err != nil {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		c.Header("Content-Type", "text/html; charset=utf-8")
		if err := gox.Render(c.Writer, ondesign.ChapterPage(ondesign.ChapterPageProps{ID: id, Chapter: chapter})); err != nil {
			c.AbortWithStatus(http.StatusInternalServerError)
		}
	})

	return r
}
