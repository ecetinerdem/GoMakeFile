package types

type Command struct {
	Line string
}

type Target struct {
	Name          string
	Prerequisites []string
	Commands      []Command
}
