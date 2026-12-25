// Writes random forms, and what the mime/multipart package of Go reads from
// them, to standard output. A line has the form in hexadecimal and the names,
// the names of the files and the contents of its parts. A dot stands for an
// empty text, and a form that Go refuses has a single `-`.
package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand"
	"mime/multipart"
	"regexp"
	"strings"
)

var loose = regexp.MustCompile("--bound( *(\n|\r[^\n])| +[^ \r\n])")

func written(value string) string {
	if value == "" {
		return "."
	}
	return fmt.Sprintf("%x", value)
}

func main() {
	source := rand.New(rand.NewSource(4))
	heads := []string{
		"Content-Disposition: form-data; name=\"a\"\r\n\r\n",
		"content-disposition:form-data;name=b\r\nContent-Type: text/html\r\n\r\n",
		"Content-Disposition: form-data; name=\"f\"; filename=\"x \\\"y\\\".png\"\r\nX-Other: 1\r\n\r\n",
	}
	parts := []string{"\r\n", "\r", "\n", "-", "--", "--bo", "--bound", "--boundx", "\r\n--boun", "text", "\x00\xff", " ", "\r\n--boundx"}
	for round := 0; round < 700; round++ {
		var body strings.Builder
		if source.Intn(4) == 0 {
			body.WriteString("before\r\n")
		}
		count := source.Intn(4)
		for part := 0; part < count; part++ {
			body.WriteString("--bound" + strings.Repeat(" ", source.Intn(3)/2) + "\r\n")
			body.WriteString(heads[source.Intn(len(heads))])
			for step := source.Intn(6); step > 0; step-- {
				body.WriteString(parts[source.Intn(len(parts))])
			}
			if source.Intn(12) > 0 {
				body.WriteString("\r\n")
			}
		}
		if source.Intn(8) > 0 {
			body.WriteString("--bound--")
			body.WriteString([]string{"", "\r\n", "\r\nafter"}[source.Intn(3)])
		}
		// Go looks at what follows the last border, which a reader of a stream
		// cannot wait for.
		if _, rest, found := strings.Cut(body.String(), "\r\n--bound--"); found && rest != "" && !strings.HasPrefix(rest, "\r\n") {
			round--
			continue
		}
		reader := multipart.NewReader(strings.NewReader(body.String()), "bound")
		var line bytes.Buffer
		// Go stops at a border with something else behind it, or takes it
		// with half a line break.
		odd := loose.MatchString(body.String())
		for {
			part, err := reader.NextRawPart()
			if err == io.EOF {
				break
			}
			var data []byte
			if err == nil {
				data, err = io.ReadAll(part)
			}
			if err != nil && strings.Contains(err.Error(), "expecting a new Part") {
				odd = true
			}
			if err != nil {
				line.Reset()
				line.WriteString(" -")
				break
			}
			// A part of a form needs a name, but Go takes any part.
			odd = odd || part.FormName() == ""
			fmt.Fprintf(&line, " %s %s %s", written(part.FormName()), written(part.FileName()), written(string(data)))
		}
		// Go refuses a line that only starts like a border, such as one with
		// other text after a blank. It is content for the standard.
		if odd {
			round--
			continue
		}
		fmt.Printf("%x%s\n", body.String(), line.String())
	}
}
