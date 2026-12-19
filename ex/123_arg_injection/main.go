// Command injection has two flavours:
//
//  1. SHELL injection: exec.Command("sh", "-c", "git clone " + url) and the
//     url is "x; rm -rf ~". Fix: never build shell strings. Pass arguments
//     as separate strings: exec.Command("git", "clone", url). Go's exec
//     does NOT invoke a shell, so ; | $( ) are just characters.
//
//  2. ARGUMENT (option) injection, which survives fix #1: the url is
//     "--upload-pack=touch /tmp/pwned". git sees an OPTION, not a URL.
//     Real CVEs have hit git wrappers, package managers and CI systems.
//     Fix: put "--" before user input ("end of options"), and validate
//     that values do not start with "-".
//
// We only BUILD the argv here (no process is started), and print it.
package main

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

var ErrUnsafe = errors.New("refusing unsafe argument")

func cloneArgs(repo, dir string) ([]string, error) {
	for _, v := range []string{repo, dir} {
		if «strings.HasPrefix(v, "-")¦false» {
			return nil, fmt.Errorf("%w: %q", ErrUnsafe, v)
		}
	}
	u, err := url.Parse(repo)
	if err != nil || (u.Scheme != "https" && u.Scheme != "ssh") {
		return nil, fmt.Errorf("%w: only https or ssh urls: %q", ErrUnsafe, repo)
	}
	return []string{"git", "clone", «"--"¦""», repo, dir}, nil
}

func main() {
	inputs := [][2]string{
		{"https://github.com/pixperk/gochocochips", "chips"},
		{"https://github.com/x/y; rm -rf ~", "y"},
		{"--upload-pack=touch /tmp/pwned", "z"},
		{"https://github.com/x/y", "-oProxyCommand=evil"},
		{"file:///etc", "etc"},
	}
	for _, in := range inputs {
		args, err := cloneArgs(in[0], in[1])
		if err != nil {
			fmt.Println("REJECT", err)
			continue
		}
		fmt.Printf("RUN    %q\n", args)
	}
	_ = strings.Join
}
