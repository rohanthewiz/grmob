package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
)

// cmdDev is the browser edit loop: grmob's dev server, run from the app's
// module (plan C3, N-141).
//
// It is what dev.sh does — `go run github.com/rohanthewiz/grmob/serve -dev`
// from the app root — plus the two checks dev.sh cannot make, both of which
// otherwise surface as a confusing first page:
//
//	the dev server compiles from this module   devServerCheck: go.sum lines for
//	                                           serve's RWeb, which an app made
//	                                           before the serve tool line lacks
//	wasm/index.html is go.mod's grmob page     the host-page check `grmob web`
//	                                           makes (written when missing)
//
// So dev.sh is optional: any directory inside the app, no shell script to
// run. The server still builds with the app's build.sh on every save — that
// script is the app's own, editable build recipe, so it stays a script, and
// `sh` is still what runs it.
//
// Every argument is passed through to the server (-addr :9000, -dir …).
func cmdDev(args []string) error {
	root, cfg, err := appContext()
	if err != nil {
		return err
	}
	if c := devServerCheck(root); !c.ok {
		return fmt.Errorf("the dev server does not compile from this app's module: %s\n%s", c.detail, c.fix)
	}
	if _, err := syncHostPage(root, cfg, false); err != nil {
		return err
	}

	cmd := exec.Command("go", append([]string{"run", grmobModule + "/serve", "-dev"}, args...)...)
	cmd.Dir = root
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	// Ctrl-C reaches the whole foreground process group: the server stops on
	// it, and so would this process, mid-wait, printing an error for what is
	// the normal way to end a dev session. So the interrupt is caught here,
	// the server is left to shut down, and its exit after one is success.
	interrupted := make(chan os.Signal, 1)
	signal.Notify(interrupted, os.Interrupt)
	defer signal.Stop(interrupted)

	err = cmd.Run()
	select {
	case <-interrupted:
		return nil
	default:
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return fmt.Errorf("the dev server exited: %w", err)
	}
	return err
}
