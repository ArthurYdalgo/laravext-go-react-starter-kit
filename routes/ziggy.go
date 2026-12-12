package routes

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"

	"go.laravel.com/routing"
	"go.laravel.com/web"
)

var (
	named  *routing.Router
	once   sync.Once
	ziggys map[string]any
)

// Ziggy returns the application's named routes in the format ziggy-js reads,
// so the frontend's route() helper works as it does with Laravel's Ziggy.
func Ziggy(r *web.Request) map[string]any {
	once.Do(func() {
		ziggys = map[string]any{}
		if named == nil {
			return
		}
		for _, route := range named.Routes() {
			if route.Name == "" {
				continue
			}
			entry := map[string]any{
				"uri":     ziggyURI(route.URI),
				"methods": slices.Clone(route.Methods),
			}
			if params := parameters(route.URI); len(params) > 0 {
				entry["parameters"] = params
			}
			if route.Domain != "" {
				entry["domain"] = route.Domain
			}
			ziggys[route.Name] = entry
		}
	})

	base, _ := url.Parse(r.FullURL())
	root := base.Scheme + "://" + base.Host
	var port any
	if p := base.Port(); p != "" {
		port, _ = strconv.Atoi(p)
	}

	return map[string]any{
		"url":      root,
		"port":     port,
		"defaults": map[string]any{},
		"routes":   ziggys,
		"location": root + r.URL.Path,
	}
}

func ziggyURI(uri string) string {
	if uri == "/" {
		return uri
	}

	return strings.TrimPrefix(uri, "/")
}

func parameters(uri string) []string {
	var names []string
	for part := range strings.SplitSeq(uri, "/") {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			name := strings.Trim(part, "{}")
			name, _, _ = strings.Cut(name, ":")
			names = append(names, strings.TrimSuffix(strings.TrimSuffix(name, "..."), "?"))
		}
	}

	return names
}
