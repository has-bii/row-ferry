package app

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/has-bii/row-ferry/backend/internal/module/auth"
	"github.com/has-bii/row-ferry/backend/internal/platform/config"
	"github.com/has-bii/row-ferry/backend/internal/platform/database"
	"github.com/has-bii/row-ferry/backend/internal/platform/logging"
)

const usage = `usage:
  rowferry                     serve the API
  rowferry migrate             apply database migrations
  rowferry user create --email EMAIL --name NAME --role admin|member
                               create a User; the password is read from stdin`

// Command is the rowferry binary's entry point. args excludes the program
// name. Passwords are read from stdin, prompting without echo when stdin is
// a terminal.
func Command(ctx context.Context, args []string, getenv func(string) string, stdin io.Reader, stdout io.Writer) error {
	switch {
	case len(args) == 0:
		a, err := FromEnv(ctx, getenv, stdout)
		if err != nil {
			return fmt.Errorf("startup failed: %w", err)
		}
		defer a.Close()
		return a.Run(ctx)
	case args[0] == "migrate" && len(args) == 1:
		cfg, err := config.Load(getenv)
		if err != nil {
			return fmt.Errorf("invalid configuration: %w", err)
		}
		if err := database.Migrate(ctx, cfg.DatabaseURL); err != nil {
			return fmt.Errorf("migrate failed: %w", err)
		}
		logging.New(stdout, cfg.LogLevel).Info("migrations applied")
		return nil
	case len(args) >= 2 && args[0] == "user" && args[1] == "create":
		return userCreate(ctx, args[2:], getenv, stdin, stdout)
	}
	return errors.New(usage)
}

func userCreate(ctx context.Context, args []string, getenv func(string) string, stdin io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("user create", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	email := fs.String("email", "", "email address")
	name := fs.String("name", "", "display name")
	roleFlag := fs.String("role", "", "admin or member")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("%w\n%s", err, usage)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected arguments %q\n%s", fs.Args(), usage)
	}
	role, err := auth.ParseRole(*roleFlag)
	if err != nil {
		return err
	}
	password, err := readPassword(stdin, stdout)
	if err != nil {
		return err
	}

	cfg, err := config.Load(getenv)
	if err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}
	if err := database.Migrate(ctx, cfg.DatabaseURL); err != nil {
		return fmt.Errorf("migrate failed: %w", err)
	}
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	u, err := auth.NewService(pool, time.Now).CreateUser(ctx, auth.NewUser{
		Email: *email, DisplayName: *name, Password: password, Role: role,
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "created %s %s\n", u.Role, u.Email)
	return nil
}

func readPassword(stdin io.Reader, prompt io.Writer) (string, error) {
	if f, ok := stdin.(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		fmt.Fprint(prompt, "Password: ")
		b, err := term.ReadPassword(int(f.Fd()))
		fmt.Fprintln(prompt)
		if err != nil {
			return "", fmt.Errorf("read password: %w", err)
		}
		return string(b), nil
	}
	line, err := bufio.NewReader(stdin).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read password: %w", err)
	}
	return strings.TrimRight(line, "\r\n"), nil
}
