package interceptor

import (
	"context"
	"os"
	"strings"

	"github.com/NARUBROWN/spine/core"
	"github.com/NARUBROWN/spine/interceptor/cors"
)

func NewCORSInterceptor() core.Interceptor {
	origins := getAllowedOrigins()

	return cors.New(cors.Config{
		AllowOrigins:     origins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
		AllowOrigin: func(_ context.Context, origin string) (bool, error) {
			return matchesWildcardOrigin(origins, origin), nil
		},
	})
}

func getAllowedOrigins() []string {
	if envOrigins := os.Getenv("CORS_ALLOWED_ORIGINS"); envOrigins != "" {
		return strings.Split(envOrigins, ",")
	}

	return []string{
		"http://localhost:3000",
		"http://localhost:8080",
		"https://ana.st",
		"https://*.ana.st",
	}
}

func matchesWildcardOrigin(patterns []string, origin string) bool {
	for _, pattern := range patterns {
		prefix, suffix, found := strings.Cut(pattern, "*")
		if !found {
			continue
		}
		if strings.HasPrefix(origin, prefix) && strings.HasSuffix(origin, suffix) {
			return true
		}
	}
	return false
}
