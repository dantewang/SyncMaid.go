package appcore

import "fmt"

// LocalizedMessage keeps arguments separate from translation keys so user
// names, paths, and diagnostics never become keys during a language change.
type LocalizedMessage struct {
	Key  string
	Args []any
}

// Messagef constructs a LocalizedMessage from a catalog key and format arguments.
func Messagef(key string, args ...any) LocalizedMessage {
	return LocalizedMessage{Key: key, Args: args}
}

// Render formats the message using lookup to translate catalog keys.
func (m LocalizedMessage) Render(lookup func(key string) string) string {
	args := append([]any(nil), m.Args...)
	for i, arg := range args {
		if nested, ok := arg.(LocalizedMessage); ok {
			args[i] = nested.Render(lookup)
		}
	}
	format := lookup(m.Key)
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}
