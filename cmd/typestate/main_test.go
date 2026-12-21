package main

import (
	"bytes"
	"errors"
	"path/filepath"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestRun(t *testing.T) {
	Convey("Given a source file with a Server struct", t, func() {
		dir := t.TempDir()
		src := filepath.Join(dir, "server.go")
		So(writeFile(dir, "server.go", []byte(sampleSrc)), ShouldBeNil)
		var stderr bytes.Buffer

		Convey("When run with -type and -file", func() {
			err := run([]string{"-type", "Server", "-file", src}, "", &stderr)

			Convey("Then it writes the builder next to the source", func() {
				So(err, ShouldBeNil)
				out, readErr := readFile(filepath.Join(dir, "server_builder.go"))
				So(readErr, ShouldBeNil)
				So(string(out), ShouldContainSubstring, "type ServerBuilder[Addr, Handler ts.Flag]")
				So(stderr.String(), ShouldContainSubstring, "typestate: wrote")
			})
		})

		Convey("When run under go:generate with only -type", func() {
			err := run([]string{"-type", "Server"}, src, &stderr)

			Convey("Then it reads the file from $GOFILE", func() {
				So(err, ShouldBeNil)
			})
		})

		Convey("When run without -type", func() {
			err := run([]string{"-file", src}, "", &stderr)

			Convey("Then it reports the missing flag", func() {
				So(errors.Is(err, errNoType), ShouldBeTrue)
			})
		})

		Convey("When run without -file outside go:generate", func() {
			err := run([]string{"-type", "Server"}, "", &stderr)

			Convey("Then it reports the missing flag", func() {
				So(errors.Is(err, errNoFile), ShouldBeTrue)
			})
		})

		Convey("When the type is not in the file", func() {
			err := run([]string{"-type", "Missing", "-file", src}, "", &stderr)

			Convey("Then it reports that the type is not found", func() {
				So(errors.Is(err, errTypeNotFound), ShouldBeTrue)
			})
		})

		Convey("When the type name would write outside the output folder", func() {
			err := writeFile(dir, "../escape_builder.go", []byte("package x\n"))

			Convey("Then the os.Root refuses the write", func() {
				So(err, ShouldNotBeNil)
			})
		})

		Convey("When the output folder does not exist", func() {
			err := run([]string{"-type", "Server", "-file", src, "-dir", filepath.Join(dir, "missing")}, "", &stderr)

			Convey("Then the write error is returned", func() {
				So(err, ShouldNotBeNil)
			})
		})
	})
}
