Add this function to `config.go`:

    func Parse(r io.Reader) (map[string]string, error)

Requirements:
- The input has one `key=value` entry per line.
- Ignore blank lines, and lines whose first non-space character is `#`.
- Split each entry at the first `=`. The value may contain more `=` characters and may be empty.
- Remove leading and trailing white space from the key and from the value.
- Return an error if a line has no `=`, if its key is empty, or if its key already appeared. The error text must contain the words `line N`, where N is the line number starting at 1. Count every line, including blank lines and comments.
- Return any error that occurs while reading from `r`.
- When returning an error, return a nil map. For empty input, return an empty, non-nil map and no error.
- Use only the standard library.
