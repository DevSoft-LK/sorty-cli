package parser

import (
	"strings"
	"unicode"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
)

// Parse converts raw terminal input into a command invocation.
func Parse(input string) (command.Invocation, error) {
	if strings.TrimSpace(input) == "" {
		return command.Invocation{}, command.NewError(
			command.ErrEmptyCommand,
			"",
			"No command provided",
		)
	}

	tokens, err := tokenize(input)

	if err != nil {
		return command.Invocation{}, err
	}

	if len(tokens) == 0 {
		return command.Invocation{}, command.NewError(
			command.ErrEmptyCommand,
			"",
			"No command provided",
		)
	}

	name := strings.ToLower(tokens[0])

	if !validCommandName(name) {
		return command.Invocation{}, command.NewError(
			command.ErrInvalidCommand,
			name,
			"Invalid command name",
		)
	}

	return command.Invocation{
		Name: name,
		Args: tokens[1:],
		Raw:  input,
	}, nil
}

// tokenize separates input into tokens while preserving
// whitespace inside quoted arguments.
func tokenize(input string) ([]string, error) {
	var tokens []string
	var current strings.Builder

	var quote rune
	tokenStarted := false

	for _, character := range input {
		if quote != 0 {
			if character == quote {
				quote = 0
			} else {
				current.WriteRune(character)
			}

			continue
		}

		switch {
		case character == '"' || character == '\'':
			quote = character
			tokenStarted = true

		case unicode.IsSpace(character):
			if tokenStarted {
				tokens = append(tokens, current.String())
				current.Reset()
				tokenStarted = false
			}

		default:
			current.WriteRune(character)
			tokenStarted = true
		}
	}

	if quote != 0 {
		return nil, command.NewError(
			command.ErrUnclosedQuote,
			"",
			"Unclosed quoted argument",
		)
	}

	if tokenStarted {
		tokens = append(tokens, current.String())
	}

	return tokens, nil
}

// validCommandName validates command names independently
// of their registration status.
func validCommandName(name string) bool {
	if name == "?" {
		return true
	}

	if name == "" {
		return false
	}

	for i, character := range name {
		isLetter := character >= 'a' && character <= 'z'
		isDigit := character >= '0' && character <= '9'

		if i == 0 {
			if !isLetter {
				return false
			}

			continue
		}

		if !isLetter && !isDigit && character != '-' {
			return false
		}
	}

	return true
}
