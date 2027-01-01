package app

import (
	"bytes"
	"embed"
)

// go:generate refreshes the embedded bundle from source. `go generate ./...`
// runs it from this package dir, so it enters views/ and rebuilds dist/. This is
// a convenience entrypoint; the hard gate is the guard test in
// status_app_bundle_test.go (`go test` fails if the bundle is missing or stale).
//
//go:generate bash -c "cd views && bun install --frozen-lockfile && bun run build"

// projectStatusViewFS embeds the built Project Status view directory. This is a
// directory embed (all:views/dist), not a single named file, so `go build`
// compiles on a clean source checkout where only dist/.gitkeep is present and
// the JS bundle has not been built: the committed placeholder satisfies the
// embed pattern. The built dist/project-status.html is gitignored and produced
// by `bun run build` (internal/app/views); CI and release run that build before
// the Go build so the real bundle is embedded. A single-file embed of an absent
// file is a hard compile error, which is why the directory pattern is used.
//
//go:embed all:views/dist
var projectStatusViewFS embed.FS

// projectStatusViewPath is the built single-file view inside the embedded dir.
const projectStatusViewPath = "views/dist/project-status.html"

// projectStatusAppURI is the ui:// resource URI for the Project Status view. The
// projects.health, projects.operations_brief, and projects.activity tools tag
// their descriptors with it via uiAppMeta.
const projectStatusAppURI = "ui://cairnline/project-status"

// A source-only Go install has no JS bundle. Do not promise an app that
// cannot perform the MCP Apps handshake.
func projectStatusHTML() string {
	data, err := projectStatusViewFS.ReadFile(projectStatusViewPath)
	if err != nil || len(bytes.TrimSpace(data)) == 0 {
		return ""
	}
	return string(data)
}

// ProjectStatusApp returns the read-only Project Status MCP Apps view. It renders
// ProjectHealth, ProjectOperationsBrief, and ProjectActivity results; a single
// stateless view backs all three tools.
func ProjectStatusApp() UIApp {
	return UIApp{
		Name:        "project_status",
		URI:         projectStatusAppURI,
		Title:       "Project Status",
		Description: "Read-only project health, operations brief, and activity view.",
		HTML:        projectStatusHTML(),
	}
}
