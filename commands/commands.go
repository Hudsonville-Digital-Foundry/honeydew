// Package commands holds Honeydew's console commands.
package commands

import (
	"context"
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"honeydew/models"
)

var All = []laravel.Command{&ResetPassword{}, &Backup{}}

// ResetPassword gives a member a new password, for installs that can't send email.
type ResetPassword struct{}

func (*ResetPassword) Name() string        { return "member:password" }
func (*ResetPassword) Description() string { return "Give a member a new password and print it" }

func (*ResetPassword) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "EMAIL", Description: "The member's email address", Required: true}}
}

func (*ResetPassword) Run(ctx context.Context, c *console.Console) error {
	member, err := model.Query[models.User]().WhereEq("email", strings.ToLower(c.Args[0])).First(ctx)
	if db.IsNotFound(err) {
		c.Errorf("No member has the email address %s.", c.Args[0])

		return console.Exit(1)
	}
	if err != nil {
		return err
	}

	password := str.Random(16)
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	if err := model.Update(ctx, &member, db.Values{"password": hashed}); err != nil {
		return err
	}
	c.Successf("%s's new password is %s", member.Name, password)

	return nil
}

// Backup writes a complete copy of the database while Honeydew runs. Copying the file itself can
// catch it halfway through a change.
type Backup struct{}

func (*Backup) Name() string        { return "backup" }
func (*Backup) Description() string { return "Write a complete copy of the database to a file" }

func (*Backup) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "FILE", Description: "Where to write the copy, replacing the last one", Required: true}}
}

func (*Backup) Run(ctx context.Context, c *console.Console) error {
	file := c.Args[0]
	partial := file + ".partial"
	if err := os.Remove(partial); err != nil && !os.IsNotExist(err) {
		return err
	}
	if _, err := db.Exec(ctx, "vacuum into ?", partial); err != nil {
		return err
	}
	if err := os.Chmod(partial, 0o600); err != nil {
		return err
	}
	if err := os.Rename(partial, file); err != nil {
		return err
	}
	c.Successf("Wrote the database to %s", file)

	return nil
}
