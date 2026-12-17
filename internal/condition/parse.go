// Parsing a condition. Each method of parser reads one level of the grammar and
// calls the next tighter one: or, and, not, then a single test. Columns and
// literals are resolved here, so evaluating a row looks nothing up.

package condition

import (
	"slices"

	"github.com/matta/bikegeo/internal/clause"
)

// Parse reads text as one condition on columns. Its error is an *Error for the
// first mistake in the text.
func Parse[Row any](columns Columns[Row], text string) (Condition[Row], error) {
	p := &parser[Row]{columns: columns, text: text, next: scan(text, 0)}
	root, err := p.either()
	if err == nil && p.next.kind != endToken {
		err = p.unexpected(`"and", "or", or the end`)
	}
	if err != nil {
		return Condition[Row]{}, err
	}
	return Condition[Row]{root: root}, nil
}

type parser[Row any] struct {
	columns Columns[Row]
	text    string
	next    token
}

// take returns the next token and moves past it.
func (p *parser[Row]) take() token {
	taken := p.next
	p.next = scan(p.text, taken.end())
	return taken
}

func (p *parser[Row]) atSymbol(symbols ...string) bool {
	return p.next.kind == symbolToken && slices.Contains(symbols, p.next.source)
}

func (p *parser[Row]) atKeyword(words ...string) bool {
	return p.next.kind == keywordToken && slices.Contains(words, p.next.text)
}

// accept moves past the next token if it is the given keyword.
func (p *parser[Row]) accept(keyword string) bool {
	if !p.atKeyword(keyword) {
		return false
	}
	p.take()
	return true
}

// unexpected reports the next token, where one of expected should be.
func (p *parser[Row]) unexpected(expected string) error {
	if p.next.kind == invalidToken {
		return p.next.mistake
	}
	return newError(UnexpectedText, p.next.offset, "expected %s, but found %s", expected, p.next.describe())
}

func (p *parser[Row]) either() (node[Row], error) {
	left, err := p.both()
	for err == nil && p.accept("or") {
		var right node[Row]
		right, err = p.both()
		left = &either[Row]{left, right}
	}
	return left, err
}

func (p *parser[Row]) both() (node[Row], error) {
	left, err := p.not()
	for err == nil && p.accept("and") {
		var right node[Row]
		right, err = p.not()
		left = &both[Row]{left, right}
	}
	return left, err
}

func (p *parser[Row]) not() (node[Row], error) {
	if p.accept("not") {
		of, err := p.not()
		return &negation[Row]{of}, err
	}
	if !p.atSymbol("(") {
		return p.test()
	}
	p.take()
	inner, err := p.either()
	if err != nil {
		return nil, err
	}
	if !p.atSymbol(")") {
		return nil, p.unexpected(`"and", "or", or ")"`)
	}
	p.take()
	return inner, nil
}

// test reads a condition with no "and", "or", or "not" around it.
func (p *parser[Row]) test() (node[Row], error) {
	left, err := p.value()
	if err != nil {
		return nil, err
	}
	if p.accept("is") {
		return p.nullTest(left)
	}
	operator, compares := operators[p.next.source]
	word := p.next
	if p.atKeyword("not") {
		word = scan(p.text, word.end())
	}
	listOrRange := word.kind == keywordToken && (word.text == "in" || word.text == "between")
	if left.read.yesNo != nil {
		if compares || listOrRange {
			return nil, comparedYesNo(left.offset, left.source)
		}
		return &isYes[Row]{*left.column}, nil
	}
	if listOrRange {
		return p.listOrRange(left)
	}
	if !compares {
		if p.next.kind == endToken || p.atSymbol(")") || p.atKeyword("and", "or") {
			return nil, newError(ValueAlone, left.offset,
				`%s is %s, not a condition; compare it with something, and repeat the column on each side of "and" and "or"`,
				left.source, left.read.typeName())
		}
		return nil, p.unexpected(`a comparison, such as "=" or "is null"`)
	}
	p.take()
	right, err := p.value()
	if err != nil {
		return nil, err
	}
	return newComparison(left, operator, right)
}

// listOrRange reads the rest of a test of left from "in" or "between", or from
// "not" before either.
func (p *parser[Row]) listOrRange(left value[Row]) (node[Row], error) {
	negated := p.accept("not")
	read := p.list
	if p.take().text == "between" {
		read = p.between
	}
	test, err := read(left)
	if negated {
		test = &negation[Row]{test}
	}
	return test, err
}

// list reads the entries after "in". The test holds when left equals any one of
// them.
func (p *parser[Row]) list(left value[Row]) (node[Row], error) {
	if !p.atSymbol("(") {
		return nil, p.unexpected(`"(" after "in"`)
	}
	opening := p.take()
	if p.atSymbol(")") {
		return nil, newError(EmptyList, opening.offset, `the list after "in" is empty; put at least one value in it`)
	}
	var test node[Row]
	for {
		entry, err := p.value()
		if err != nil {
			return nil, err
		}
		equal, err := newComparison(left, operators["="], entry)
		if err != nil {
			return nil, err
		}
		if test == nil {
			test = equal
		} else {
			test = &either[Row]{test, equal}
		}
		if p.atSymbol(")") {
			p.take()
			return test, nil
		}
		if !p.atSymbol(",") {
			return nil, p.unexpected(`"," or ")"`)
		}
		p.take()
	}
}

// between reads the two ends after "between", both of which are in the range.
func (p *parser[Row]) between(left value[Row]) (node[Row], error) {
	low, err := p.value()
	if err != nil {
		return nil, err
	}
	aboveLow, err := newComparison(left, operators[">="], low)
	if err != nil {
		return nil, err
	}
	if !p.accept("and") {
		return nil, p.unexpected(`"and" between the two ends of the range`)
	}
	high, err := p.value()
	if err != nil {
		return nil, err
	}
	belowHigh, err := newComparison(left, operators["<="], high)
	if err != nil {
		return nil, err
	}
	if low.column == nil && high.column == nil && low.read.number != nil {
		lowest, _ := low.read.number(nil).Get()
		highest, _ := high.read.number(nil).Get()
		if lowest > highest {
			return nil, newError(UpsideDownRange, low.offset,
				`the range from %s to %s is upside down; put the smaller number first, as in "between %s and %s"`,
				low.source, high.source, high.source, low.source)
		}
	}
	return &both[Row]{aboveLow, belowHigh}, nil
}

// nullTest reads the rest of a test of left after "is".
func (p *parser[Row]) nullTest(left value[Row]) (node[Row], error) {
	negated := p.accept("not")
	if !p.accept("null") {
		return nil, p.unexpected(`"null" or "not null" after "is"`)
	}
	if left.column == nil {
		return nil, newError(NoColumn, left.offset,
			"this tests %s without naming a column, so it is the same for every row", left.source)
	}
	test := &isNull[Row]{*left.column}
	if negated {
		return &negation[Row]{test}, nil
	}
	return test, nil
}

func comparedYesNo(offset int, source string) error {
	return newError(ComparedYesNo, offset,
		`%s can't be compared; write a yes-or-no column by itself, as in "column" or "not column", or test it with "is null"`, source)
}

// value is one side of a comparison: a column, or a literal. A literal's reader
// ignores the row, so it may be given nil.
type value[Row any] struct {
	read   reader[Row]
	column *Column[Row] // nil for a literal
	offset int
	source string
}

// newComparison checks that two values may be compared. The caller checks that
// left is not a yes-or-no column, because that is a mistake before right is
// read.
func newComparison[Row any](left value[Row], operator operator, right value[Row]) (node[Row], error) {
	if right.read.yesNo != nil {
		return nil, comparedYesNo(right.offset, right.source)
	}
	if (left.read.number != nil) != (right.read.number != nil) {
		return nil, newError(MismatchedTypes, right.offset, "%s is %s and %s is %s, so they can't be compared",
			left.source, left.read.typeName(), right.source, right.read.typeName())
	}
	switch {
	case left.column == nil && right.column == nil:
		return nil, newError(NoColumn, left.offset,
			"comparing %s with %s names no column, so the answer is the same for every row", left.source, right.source)
	case left.column != nil && right.column != nil:
		if left.read.text != nil {
			return nil, newError(Unsupported, right.offset,
				"comparing two text columns isn't supported; compare %s with text in single quotes", left.source)
		}
		if left.column.quantity != right.column.quantity {
			return nil, newError(MismatchedQuantities, right.offset,
				"%s measures %s and %s measures %s, so they can't be compared",
				left.source, left.column.quantity, right.source, right.column.quantity)
		}
	case !operator.testsEquality():
	case left.column != nil:
		if err := checkAllowed(left, right); err != nil {
			return nil, err
		}
	default:
		if err := checkAllowed(right, left); err != nil {
			return nil, err
		}
	}
	return &comparison[Row]{left: left, right: right, operator: operator}, nil
}

// checkAllowed rejects a literal that the column it is compared with can never
// equal.
func checkAllowed[Row any](column, literal value[Row]) error {
	allowed := column.column.allowed
	if len(allowed) == 0 {
		return nil
	}
	text, _ := literal.read.text(nil).Get()
	if slices.Contains(allowed, text) {
		return nil
	}
	return unknownValue(column.source, literal.offset, text, allowed)
}

// value reads a column or a literal, and rejects arithmetic on it.
func (p *parser[Row]) value() (value[Row], error) {
	read, err := p.operand()
	if err == nil && p.atSymbol("+", "-", "*", "/", "%", "|") {
		return value[Row]{}, noArithmetic(p.next)
	}
	return read, err
}

func noArithmetic(symbol token) error {
	return newError(Unsupported, symbol.offset,
		"calculations aren't supported, but found %s; text with a symbol in it goes in single quotes", symbol.describe())
}

func (p *parser[Row]) operand() (value[Row], error) {
	first := p.next
	switch first.kind {
	case wordToken:
		p.take()
		if p.atSymbol("(") {
			return value[Row]{}, newError(Unsupported, first.offset, "functions aren't supported, but found %s(", first.source)
		}
		column, ok := p.columns.find(first.source)
		if !ok {
			return value[Row]{}, unknownColumn(first, p.columns.names())
		}
		return value[Row]{read: column.read, column: &column, offset: first.offset, source: first.source}, nil
	case textToken:
		p.take()
		literal := clause.Present(first.text)
		read := reader[Row]{text: func(*Row) clause.Optional[string] { return literal }}
		return value[Row]{read: read, offset: first.offset, source: first.source}, nil
	case numberToken:
		p.take()
		return number[Row](first.offset, first.source, first.number), nil
	case symbolToken:
		if p.atSymbol("+", "-") {
			return p.signedNumber()
		}
		if p.atSymbol("(") {
			return value[Row]{}, newError(Unsupported, first.offset,
				"parentheses around a value aren't supported, only around a condition")
		}
	case keywordToken:
		switch first.text {
		case "null":
			return value[Row]{}, newError(ComparedWithNull, first.offset,
				`a comparison with null never matches a row; write "column is null" or "column is not null" instead`)
		case "true", "false":
			return value[Row]{}, comparedYesNo(first.offset, first.source)
		}
	case endToken, invalidToken:
	}
	return value[Row]{}, p.unexpected("a column, a number, or text in single quotes")
}

func (p *parser[Row]) signedNumber() (value[Row], error) {
	sign := p.take()
	if p.next.kind == invalidToken {
		return value[Row]{}, p.next.mistake
	}
	if p.next.kind != numberToken {
		return value[Row]{}, noArithmetic(sign)
	}
	digits := p.take()
	signed := digits.number
	if sign.source == "-" {
		signed = -signed
	}
	return number[Row](sign.offset, p.text[sign.offset:digits.end()], signed), nil
}

func number[Row any](offset int, source string, literal float64) value[Row] {
	present := clause.Present(literal)
	read := reader[Row]{number: func(*Row) clause.Optional[float64] { return present }}
	return value[Row]{read: read, offset: offset, source: source}
}
