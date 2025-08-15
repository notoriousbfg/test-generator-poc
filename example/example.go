package example

import "context"

type Language interface {
	SayHello()
}

type Person struct {
	Speech Language
}

func (p *Person) SayHello(ctx context.Context, name string, age int, location string) {
	p.Speech.SayHello()
}
