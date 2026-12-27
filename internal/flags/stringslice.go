package flags

import (
	"strings"
)

type (
	StringSlice []string
)

func (s *StringSlice) String() string {
	return strings.Join(*s, ",")
}
func (s *StringSlice) Set(v string) error {
	for _, item := range strings.Split(v, ",") {
		if t := strings.TrimSpace(item); t != "" {
			*s = append(*s, t)
		}
	}
	return nil
}
