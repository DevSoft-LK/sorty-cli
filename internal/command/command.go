package command

// Category identifies the functional group of a command.
type Category string

const (
	CategoryFilesystem    Category = "filesystem"
	CategoryUtility       Category = "utility"
	CategoryOrganization  Category = "organization"
	CategoryAssistant     Category = "assistant"
	CategoryChallenge     Category = "challenge"
	CategoryConfiguration Category = "configuration"
)

// UnlimitedArguments indicates that a command has no
// fixed maximum argument count.
const UnlimitedArguments = -1

// Definition describes a registered Sorty command.
type Definition struct {
	Name        string
	Description string
	Usage       string
	Category    Category
	Aliases     []string
	MinArgs     int
	MaxArgs     int
}

// Invocation represents a parsed command submitted by
// the user.
type Invocation struct {
	Name string
	Args []string
	Raw  string
}
