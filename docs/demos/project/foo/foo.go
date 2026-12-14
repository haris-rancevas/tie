package foo

import "strings"

type Foo struct {
	greeting string
}

func New(greeting string) *Foo {
	return &Foo{greeting: greeting}
}

func (f *Foo) Greet(name string) string {
	return f.greeting + ", " + name
}

func (f *Foo) Words() []string {
	return strings.Fields(f.greeting)
}
