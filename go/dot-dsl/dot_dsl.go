package dotdsl

import (
	"errors"
	"fmt"
	"maps"
	"strconv"
)

// Properties holds the properties of a node or edge.
// The values can be int, bool or string.
type Properties map[string]any

// Graph stores the parts of a dot graph.
// All entities are stored as a Properties map (`nil` Properties when none set)
// attrs is the Properties for the entire Graph, vs a specific node or edge.
type Graph struct {
	nodes map[string]Properties
	edges map[string]Properties
	attrs Properties
}

// Parse creates a Graph from a text blob.
func Parse(input string) (*Graph, error) {
	t, input, err := consume(tokenIdent, input)
	if err != nil {
		return nil, err
	}

	if t.content != "graph" {
		return nil, fmt.Errorf("expected graph, got %s", t.content)
	}

	_, input, err = consume(tokenLeftBrace, input)
	if err != nil {
		return nil, err
	}

	graph := Graph{
		nodes: make(map[string]Properties),
		edges: make(map[string]Properties),
	}
	var nodeName string
	var edgeChain []string
	t, input = nextToken(input)
	for t.kind != tokenRightBrace {
		switch t.kind {
		case tokenIdent:
			if nodeName != "" {
				return nil, fmt.Errorf("unexpected ident %q", nodeName)
			}

			nodeName = t.content

			if _, ok := graph.nodes[nodeName]; !ok {
				graph.nodes[nodeName] = nil
			}
		case tokenLeftBracket:
			t, input = nextToken(input)
			if t.kind == tokenRightBracket {
				return nil, errors.New("empty attribute list is invalid")
			}

			properties := make(Properties)
			for t.kind != tokenRightBracket {
				switch t.kind {
				case tokenIdent:
					var err error
					_, input, err = consume(tokenEqual, input)
					if err != nil {
						return nil, err
					}

					name := t.content
					t, input = nextToken(input)
					switch t.kind {
					case tokenString:
						properties[name] = t.content
					case tokenIdent:
						switch t.content {
						case "true":
							properties[name] = true
						case "false":
							properties[name] = false
						default:
							properties[name] = t.content
						}
					case tokenNumber:
						value, err := strconv.Atoi(t.content)
						if err != nil {
							return nil, err
						}

						properties[name] = value
					default:
						return nil, fmt.Errorf("expect a string or a number, got %q", t)
					}
				default:
					return nil, fmt.Errorf("unexpected token %q", t)
				}

				t, input = nextToken(input)
			}

			if nodeName == "" {
				if graph.attrs == nil {
					graph.attrs = make(Properties)
				}

				maps.Copy(graph.attrs, properties)
			} else if len(edgeChain) == 0 {
				if graph.nodes[nodeName] == nil {
					graph.nodes[nodeName] = make(Properties)
				}

				maps.Copy(graph.nodes[nodeName], properties)
			} else {
				edgeChain = append(edgeChain, nodeName)

				for i := 1; i < len(edgeChain); i++ {
					edgeName := getEdgeName(
						edgeChain[i-1],
						edgeChain[i],
					)

					maps.Copy(graph.edges[edgeName], properties)
				}
			}
		case tokenEdge:
			edgeChain = append(edgeChain, nodeName)

			var end token
			end, input, err = consume(tokenIdent, input)
			if err != nil {
				return nil, err
			}

			if _, ok := graph.nodes[end.content]; !ok {
				graph.nodes[end.content] = nil
			}

			edgeName := getEdgeName(nodeName, end.content)
			graph.edges[edgeName] = make(Properties)
			nodeName = end.content
		case tokenSemicolon:
			nodeName = ""
			edgeChain = edgeChain[:0]
		default:
			return nil, fmt.Errorf("unexpected token %q", t)
		}

		t, input = nextToken(input)
	}

	if input != "" {
		return nil, fmt.Errorf("expected EOF, got %q", input)
	}

	return &graph, nil
}

func Valid(input string) bool {
	_, err := Parse(input)

	return err == nil
}

func consume(kind tokenKind, input string) (token, string, error) {
	t, rest := nextToken(input)
	if t.kind != kind {
		return token{}, input, fmt.Errorf("expected %q, got %q", kind, t.kind)
	}

	return t, rest, nil
}

func getEdgeName(a, b string) string {
	if a < b {
		a, b = b, a
	}

	return fmt.Sprintf("{%s %s}", b, a)
}

type tokenKind int

const (
	tokenError tokenKind = iota
	tokenLeftBrace
	tokenRightBrace
	tokenLeftBracket
	tokenRightBracket
	tokenEqual
	tokenSemicolon
	tokenEdge
	tokenString
	tokenNumber
	tokenIdent
)

func (k tokenKind) String() string {
	switch k {
	case tokenLeftBrace:
		return "left brace"
	case tokenRightBrace:
		return "right brace"
	case tokenLeftBracket:
		return "left bracket"
	case tokenRightBracket:
		return "right bracket"
	case tokenEqual:
		return "equal"
	case tokenSemicolon:
		return "semicolon"
	case tokenEdge:
		return "edge"
	case tokenString:
		return "string"
	case tokenNumber:
		return "number"
	case tokenIdent:
		return "ident"
	case tokenError:
		return "error"
	default:
		panic(fmt.Sprintf("unknown token kind: %d", k))
	}
}

type token struct {
	kind    tokenKind
	content string
}

func (t token) String() string {
	switch t.kind {
	case tokenString, tokenNumber, tokenError:
		return fmt.Sprintf("%s: %q", t.kind, t.content)
	case tokenLeftBrace, tokenRightBrace, tokenLeftBracket, tokenRightBracket, tokenEqual, tokenSemicolon, tokenEdge, tokenIdent:
		return t.kind.String()
	default:
		panic(fmt.Sprintf("unknown token kind: %d", t.kind))
	}
}

func nextToken(input string) (token, string) {
	i := 0
	for i < len(input) {
		if input[i] == '#' {
			i++

			for i < len(input) && input[i] != '\n' {
				i++
			}
			continue
		} else if input[i] == '/' && i < len(input) && input[i+1] == '/' {
			i += 2

			for i < len(input) && input[i] != '\n' {
				i++
			}
			continue
		} else if input[i] == ' ' || input[i] == '\n' {
			i++
			continue
		}

		break
	}

	input = input[i:]

	switch c := input[0]; c {
	case '{':
		return token{kind: tokenLeftBrace}, input[1:]
	case '}':
		return token{kind: tokenRightBrace}, input[1:]
	case '[':
		return token{kind: tokenLeftBracket}, input[1:]
	case ']':
		return token{kind: tokenRightBracket}, input[1:]
	case '=':
		return token{kind: tokenEqual}, input[1:]
	case ';':
		return token{kind: tokenSemicolon}, input[1:]
	case '-':
		if input[1] != '-' {
			return token{
				kind:    tokenError,
				content: fmt.Sprintf("expected a second dash for an edge, got %q", c),
			}, input
		}

		return token{kind: tokenEdge}, input[2:]
	case '"':
		end := -1
		for i := 1; i < len(input); i++ {
			if input[i] == '"' {
				end = i
				break
			}
		}

		if end == -1 {
			return token{kind: tokenError, content: "unterminated string literal"}, input
		}

		return token{kind: tokenString, content: input[1:end]}, input[end+1:]
	default:
		if c >= '0' && c <= '9' {
			end := 1
			for i := 1; i < len(input); i++ {
				if input[i] < '0' || input[i] > '9' {
					end = i
					break
				}
			}

			return token{kind: tokenNumber, content: input[:end]}, input[end:]
		} else if c >= 'a' && c <= 'z' {
			end := 1
			for i := 1; i < len(input); i++ {
				if input[i] < 'a' || input[i] > 'z' {
					end = i
					break
				}
			}

			return token{kind: tokenIdent, content: input[:end]}, input[end:]
		} else {
			return token{kind: tokenError, content: "unexpected input"}, input
		}
	}
}
