// Command gitc is GitComm with stage-all (-sa) and auto-push (-ap) enabled by
// default. Flags still override: run `gitc -sa=false -ap=false` to only
// generate a commit message.
package main

import "github.com/ktappdev/gitcomm/internal/app"

func main() {
	app.Run(true, true)
}
