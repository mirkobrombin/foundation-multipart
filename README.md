# multipart

Forms with files, as browsers send them, for Foundation programs: `multipart/form-data` of RFC 7578.

- `Parse` reads a whole form. `Value` and `Values` return its fields, `File` and `Files` its files.
- `NewReader` reads a form that comes in pieces and does not hold files in memory. `Write` takes a piece, and `Next`
  returns an `Event`: a `Part` starts, some `Data` of it, `More` is needed, or the form is at its `End`.
- `NewWriter` writes a form: `Field`, `File`, or `StartFile` and `EndFile` around a large content, and then `Finish`.
  `Type` returns the type for the head of the request.

The name of a file comes from outside, so never use `FileName` as a path. `SafeName` returns it without folders. A form
may have 1000 parts, with heads of 16 KiB, and `MostParts` and `MostHead` of the reader change that. The length of the
whole request is for the server to limit.

Parts without a name, heads with a line or a parameter twice, and line breaks without a carriage return around the
borders are not taken, for programs disagree about them. Names in the old form `filename*` are ignored, as the standard
asks.

## Use

```
dependency multipart ^0.1.0 registry foundation
dependency octets ^0.1.0 registry foundation
```

```foundation
import multipart
import octets

fn titleOf(kind String, body octets.Octets) Result<String, String> {
    const form = multipart.Parse(kind, body) else reason {
        return .Err(reason)
    }
    const title = form.Value("title") else {
        return .Err("the title is missing")
    }
    .Ok(title)
}
```

The tests read 700 random forms, each in pieces of six sizes, and compare with the reader of Go. `gen/main.go` writes
them. Another form was sent by curl.

## License

MIT OR Apache-2.0.
