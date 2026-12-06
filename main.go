// Command tenon-demo is a Tenon application: HTML pages and a JSON API, with
// health probes on the management port.
//
// Develop with live reload:
//
//	go tool tenon dev
//
// config/ and static/ are embedded in the binary; environment variables
// (TENON_...) and --key=value arguments override the configuration.
//
// The database comes from datasource.url. Add a table and its pages with
//
//	go tool tenon gen resource Article title:string body:text
//
// and run the migrations with TENON_MIGRATE=up (or data.migrate-on-start).
package main

import (
	"embed"
	"io/fs"

	"github.com/smxgit/tenon"
	"github.com/smxgit/tenon/starters/sqlite"
	"github.com/smxgit/tenon/web"
)

//go:embed config static
var files embed.FS

// migrations are the SQL migrations, applied in order: see their README.
//
//go:embed migrations
var migrations embed.FS

func main() {
	tenon.Run(wire, tenon.Embed(files))
}

// wire is the whole application: every dependency is a function call.
func wire(a *tenon.App) error {
	// Every route is public unless it says otherwise.
	a.Access(web.Public())
	a.Layout(layout)

	db := a.Database(sqlite.Driver())
	sub, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return err
	}
	a.Migrations(sub)
	mountTasks(a, db)

	a.Page("/", home())
	a.GET("/greet", greet)
	a.GET("/api/hello", hello)
	return nil
}
