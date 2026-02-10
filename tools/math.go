package tools

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"

	"google.golang.org/genai"
)

// CalculateTool evaluates mathematical expressions.
type CalculateTool struct{}

func (t *CalculateTool) Name() string { return "calculate" }
func (t *CalculateTool) Description() string {
	return "Evaluate a mathematical expression. Supports +, -, *, /, ^, parentheses, and common functions (sqrt, abs, sin, cos, tan, log, ln, pi, e)."
}

func (t *CalculateTool) Parameters() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"expression": {
				Type:        genai.TypeString,
				Description: "The mathematical expression to evaluate (e.g., '2 + 3 * 4', 'sqrt(16)', '2^10')",
			},
		},
		Required: []string{"expression"},
	}
}

func (t *CalculateTool) Execute(args map[string]any) (string, error) {
	expr, ok := args["expression"].(string)
	if !ok || expr == "" {
		return "", fmt.Errorf("expression is required")
	}

	result, err := evalExpr(expr)
	if err != nil {
		return "", fmt.Errorf("failed to evaluate expression: %w", err)
	}

	// Format nicely: integer if whole number, otherwise float
	if result == math.Trunc(result) && !math.IsInf(result, 0) && !math.IsNaN(result) {
		return fmt.Sprintf("%s = %d", expr, int64(result)), nil
	}
	return fmt.Sprintf("%s = %g", expr, result), nil
}

// Simple recursive descent expression parser
type parser struct {
	input string
	pos   int
}

func evalExpr(expr string) (float64, error) {
	p := &parser{input: strings.TrimSpace(expr), pos: 0}
	result, err := p.parseExpression()
	if err != nil {
		return 0, err
	}
	p.skipSpaces()
	if p.pos < len(p.input) {
		return 0, fmt.Errorf("unexpected character at position %d: '%c'", p.pos, p.input[p.pos])
	}
	return result, nil
}

func (p *parser) parseExpression() (float64, error) {
	return p.parseAddSub()
}

func (p *parser) parseAddSub() (float64, error) {
	left, err := p.parseMulDiv()
	if err != nil {
		return 0, err
	}

	for {
		p.skipSpaces()
		if p.pos >= len(p.input) {
			break
		}
		op := p.input[p.pos]
		if op != '+' && op != '-' {
			break
		}
		p.pos++
		right, err := p.parseMulDiv()
		if err != nil {
			return 0, err
		}
		if op == '+' {
			left += right
		} else {
			left -= right
		}
	}
	return left, nil
}

func (p *parser) parseMulDiv() (float64, error) {
	left, err := p.parsePower()
	if err != nil {
		return 0, err
	}

	for {
		p.skipSpaces()
		if p.pos >= len(p.input) {
			break
		}
		op := p.input[p.pos]
		if op != '*' && op != '/' && op != '%' {
			break
		}
		p.pos++
		right, err := p.parsePower()
		if err != nil {
			return 0, err
		}
		switch op {
		case '*':
			left *= right
		case '/':
			if right == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			left /= right
		case '%':
			if right == 0 {
				return 0, fmt.Errorf("modulo by zero")
			}
			left = math.Mod(left, right)
		}
	}
	return left, nil
}

func (p *parser) parsePower() (float64, error) {
	base, err := p.parseUnary()
	if err != nil {
		return 0, err
	}

	p.skipSpaces()
	if p.pos < len(p.input) && p.input[p.pos] == '^' {
		p.pos++
		exp, err := p.parseUnary()
		if err != nil {
			return 0, err
		}
		return math.Pow(base, exp), nil
	}
	return base, nil
}

func (p *parser) parseUnary() (float64, error) {
	p.skipSpaces()
	if p.pos < len(p.input) && p.input[p.pos] == '-' {
		p.pos++
		val, err := p.parsePrimary()
		if err != nil {
			return 0, err
		}
		return -val, nil
	}
	if p.pos < len(p.input) && p.input[p.pos] == '+' {
		p.pos++
	}
	return p.parsePrimary()
}

func (p *parser) parsePrimary() (float64, error) {
	p.skipSpaces()

	if p.pos >= len(p.input) {
		return 0, fmt.Errorf("unexpected end of expression")
	}

	// Parenthesized expression
	if p.input[p.pos] == '(' {
		p.pos++
		val, err := p.parseExpression()
		if err != nil {
			return 0, err
		}
		p.skipSpaces()
		if p.pos >= len(p.input) || p.input[p.pos] != ')' {
			return 0, fmt.Errorf("missing closing parenthesis")
		}
		p.pos++
		return val, nil
	}

	// Function or constant
	if unicode.IsLetter(rune(p.input[p.pos])) {
		name := p.parseIdentifier()
		switch strings.ToLower(name) {
		case "pi":
			return math.Pi, nil
		case "e":
			return math.E, nil
		case "sqrt":
			arg, err := p.parseFuncArg()
			if err != nil {
				return 0, err
			}
			return math.Sqrt(arg), nil
		case "abs":
			arg, err := p.parseFuncArg()
			if err != nil {
				return 0, err
			}
			return math.Abs(arg), nil
		case "sin":
			arg, err := p.parseFuncArg()
			if err != nil {
				return 0, err
			}
			return math.Sin(arg), nil
		case "cos":
			arg, err := p.parseFuncArg()
			if err != nil {
				return 0, err
			}
			return math.Cos(arg), nil
		case "tan":
			arg, err := p.parseFuncArg()
			if err != nil {
				return 0, err
			}
			return math.Tan(arg), nil
		case "log", "log10":
			arg, err := p.parseFuncArg()
			if err != nil {
				return 0, err
			}
			return math.Log10(arg), nil
		case "ln":
			arg, err := p.parseFuncArg()
			if err != nil {
				return 0, err
			}
			return math.Log(arg), nil
		case "ceil":
			arg, err := p.parseFuncArg()
			if err != nil {
				return 0, err
			}
			return math.Ceil(arg), nil
		case "floor":
			arg, err := p.parseFuncArg()
			if err != nil {
				return 0, err
			}
			return math.Floor(arg), nil
		default:
			return 0, fmt.Errorf("unknown function or constant: %s", name)
		}
	}

	// Number
	return p.parseNumber()
}

func (p *parser) parseFuncArg() (float64, error) {
	p.skipSpaces()
	if p.pos >= len(p.input) || p.input[p.pos] != '(' {
		return 0, fmt.Errorf("expected '(' after function name")
	}
	p.pos++
	val, err := p.parseExpression()
	if err != nil {
		return 0, err
	}
	p.skipSpaces()
	if p.pos >= len(p.input) || p.input[p.pos] != ')' {
		return 0, fmt.Errorf("expected ')' after function argument")
	}
	p.pos++
	return val, nil
}

func (p *parser) parseNumber() (float64, error) {
	p.skipSpaces()
	start := p.pos
	for p.pos < len(p.input) && (unicode.IsDigit(rune(p.input[p.pos])) || p.input[p.pos] == '.') {
		p.pos++
	}
	if start == p.pos {
		if p.pos < len(p.input) {
			return 0, fmt.Errorf("unexpected character: '%c'", p.input[p.pos])
		}
		return 0, fmt.Errorf("expected number")
	}
	return strconv.ParseFloat(p.input[start:p.pos], 64)
}

func (p *parser) parseIdentifier() string {
	start := p.pos
	for p.pos < len(p.input) && (unicode.IsLetter(rune(p.input[p.pos])) || unicode.IsDigit(rune(p.input[p.pos]))) {
		p.pos++
	}
	return p.input[start:p.pos]
}

func (p *parser) skipSpaces() {
	for p.pos < len(p.input) && p.input[p.pos] == ' ' {
		p.pos++
	}
}
