package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var (
	errNoType = errors.New("-type is required (e.g. -type Client,Server)")
	errNoFile = errors.New("-file is required when not run under go:generate")
)

func main() {
	if err := run(os.Args[1:], os.Getenv("GOFILE"), os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "typestate:", err)
		os.Exit(1)
	}
}

// run parses args and writes one builder file per -type. gofile is the
// $GOFILE value that go:generate sets.
func run(args []string, gofile string, stderr io.Writer) error {
	fs := flag.NewFlagSet("typestate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	typeList := fs.String("type", "", "comma-separated struct type names to generate builders for (required)")
	file := fs.String("file", gofile, "source file containing the struct(s); defaults to $GOFILE under go:generate")
	outDir := fs.String("dir", "", "output directory; defaults to the source file's directory")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if *typeList == "" {
		return errNoType
	}
	if *file == "" {
		return errNoFile
	}

	src, err := readFile(*file)
	if err != nil {
		return err
	}

	dir := *outDir
	if dir == "" {
		dir = filepath.Dir(*file)
	}

	for typeName := range strings.SplitSeq(*typeList, ",") {
		typeName = strings.TrimSpace(typeName)
		if typeName == "" {
			continue
		}
		spec, err := parse(*file, src, typeName)
		if err != nil {
			return err
		}
		out, err := generate(spec)
		if err != nil {
			return err
		}
		outName := strings.ToLower(typeName) + "_builder.go"
		if err := writeFile(dir, outName, out); err != nil {
			return err
		}
		outPath := filepath.Join(dir, outName)
		if _, err := fmt.Fprintln(stderr, "typestate: wrote", outPath); err != nil {
			return err
		}
	}
	return nil
}

// readFile reads path through an os.Root at its folder.
func readFile(path string) ([]byte, error) {
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	return root.ReadFile(filepath.Base(path))
}

// writeFile writes data to name inside dir. The os.Root stops a name such as
// "../x" from writing outside dir. Create applies the umask, so the file gets
// the same mode as any other source file the user creates.
func writeFile(dir, name string, data []byte) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	f, err := root.Create(name)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
