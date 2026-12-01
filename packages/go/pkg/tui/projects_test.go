package tui

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/terminaldotshop/terminal/go/pkg/resource"
)

func TestLoadProjectsIncludesLaravelWhenAPIIsMissingIt(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/project" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"data":[{"name":"Spring Boot deployment"}]}`)
	}))
	t.Cleanup(server.Close)
	oldURL := resource.Resource.Api.Url
	resource.Resource.Api.Url = server.URL
	t.Cleanup(func() { resource.Resource.Api.Url = oldURL })

	projects := LoadProjects()
	if len(projects) != 2 || projects[0].Name != "Spring Boot deployment" || projects[1].Name != "Laravel Web App Deployment with CI/CD Pipeline" {
		t.Fatalf("expected API project followed by the bundled Laravel project, got %+v", projects)
	}
}
