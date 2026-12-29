package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type manifest struct {
	Name            string         `json:"name"`
	ShortName       string         `json:"short_name"`
	Display         string         `json:"display"`
	ThemeColor      string         `json:"theme_color"`
	BackgroundColor string         `json:"background_color"`
	Scope           string         `json:"scope"`
	StartURL        string         `json:"start_url"`
	Icons           []manifestIcon `json:"icons"`
}

type manifestIcon struct {
	Src     string `json:"src"`
	Sizes   string `json:"sizes"`
	Type    string `json:"type"`
	Purpose string `json:"purpose"`
}

func loadManifest(t *testing.T) manifest {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("public", "manifest.json"))
	require.NoError(t, err)
	var m manifest
	require.NoError(t, json.Unmarshal(content, &m))
	return m
}

func hasPurpose(icon manifestIcon, purpose string) bool {
	if icon.Purpose == "" {
		return purpose == "any"
	}
	for _, p := range strings.Fields(icon.Purpose) {
		if p == purpose {
			return true
		}
	}
	return false
}

func TestManifest_IsInstallable(t *testing.T) {
	m := loadManifest(t)

	assert.NotEmpty(t, m.Name)
	assert.NotEmpty(t, m.ShortName)
	assert.Equal(t, "standalone", m.Display)
	assert.Equal(t, "./", m.StartURL)

	var has192, has512, hasMaskable bool
	for _, icon := range m.Icons {
		if icon.Sizes == "192x192" && hasPurpose(icon, "any") {
			has192 = true
		}
		if icon.Sizes == "512x512" && hasPurpose(icon, "any") {
			has512 = true
		}
		if hasPurpose(icon, "maskable") {
			hasMaskable = true
		}
	}
	assert.True(t, has192, "manifest needs a 192x192 any icon")
	assert.True(t, has512, "manifest needs a 512x512 any icon")
	assert.True(t, hasMaskable, "manifest needs a maskable icon")
	assert.Equal(t, m.BackgroundColor, m.ThemeColor)
}

func TestManifest_IconURLsAreRelative(t *testing.T) {
	m := loadManifest(t)

	for _, value := range []string{m.Scope, m.StartURL} {
		assert.False(t, strings.HasPrefix(value, "/"), "%q must be relative", value)
		assert.False(t, strings.Contains(value, "://"), "%q must be relative", value)
	}
	for _, icon := range m.Icons {
		assert.False(t, strings.HasPrefix(icon.Src, "/"), "%q must be relative", icon.Src)
		assert.False(t, strings.Contains(icon.Src, "://"), "%q must be relative", icon.Src)
	}
}

func TestManifest_IconsExistAndAreServed(t *testing.T) {
	m := loadManifest(t)
	r := mux.NewRouter()
	Register(r)

	for _, icon := range m.Icons {
		_, err := os.Stat(filepath.Join("public", icon.Src))
		require.NoError(t, err, "icon %s is missing from ui/public", icon.Src)

		req := httptest.NewRequest(http.MethodGet, "/"+icon.Src, nil)
		assert.True(t, r.Match(req, &mux.RouteMatch{}), "no route serves /%s", icon.Src)
	}
}

func TestIndexHTML_LinkedAssetsAreServed(t *testing.T) {
	content, err := os.ReadFile("index.html")
	require.NoError(t, err)

	r := mux.NewRouter()
	Register(r)

	matches := regexp.MustCompile(`href="(/[^"]+)"`).FindAllStringSubmatch(string(content), -1)
	require.NotEmpty(t, matches)
	for _, match := range matches {
		href := match[1]
		name := strings.TrimPrefix(href, "/")
		_, err := os.Stat(filepath.Join("public", name))
		assert.NoError(t, err, "linked asset %s is missing from ui/public", href)
		req := httptest.NewRequest(http.MethodGet, href, nil)
		assert.True(t, r.Match(req, &mux.RouteMatch{}), "no route serves %s", href)
	}
}

func TestIndexHTML_ThemeColorMatchesManifest(t *testing.T) {
	m := loadManifest(t)
	content, err := os.ReadFile("index.html")
	require.NoError(t, err)

	match := regexp.MustCompile(`<meta\s+name="theme-color"\s+content="([^"]+)"`).FindStringSubmatch(string(content))
	require.Len(t, match, 2)
	assert.Equal(t, m.ThemeColor, match[1])
}
