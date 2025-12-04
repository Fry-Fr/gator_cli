### gator
An RSS Feed aggrigator.<br>
Fetches and stores posts from added Rss feed links.
<br>
<br>
<span style="color: #1c8c3eff;">Install</span><br>
• Postgresql & Go

<span style="color: #1c8c3eff;">Add file</span> <span style="color: #1c588cff;">~/.gatorconfig.json</span> into <span style="color: #1c588cff">USER_HOME_DIR</span><br>

Example <span style="color: #1c588cff;">~/.gatorconfig.json</span>
```
{
  "FilePath": "/Users/[username]/.gatorconfig.json",
  "db_url": "postgres://user:password@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

Run `go install github.com/Fry-Fr/gator_cli@latest`
<br>
Run `gator help` - list available commands

***
Developer use

Use `goose` for SQL migrations tool for Go.
<br>
`go install github.com/pressly/goose/v3/cmd/goose@latest`
<br>
run migrations
<br>
`goose postgres "postgres://user:password@localhost:5432/gator" up`
<br>
roll back last migration
<br>
`goose postgres "postgres://user:password@localhost:5432/gator" down`
```
cd sql/schema
goose -s create new_migrations sql
```
>**-s** *use sequential numbering for new migrations*

Use `sqlc` to generate functions in Go from raw SQL queries, 
<br>
`go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`
>from root of project, run `sqlc generate`. (*It looks for the *<u>sqlc.yaml</u>* config file)