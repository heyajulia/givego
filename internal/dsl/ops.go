package dsl

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Operation represents a transformation operation
type Operation interface {
	Apply(row map[string]any, headers *[]string) error
}

// RenameOp renames a column
type RenameOp struct {
	OldName string
	NewName string
	applied bool
}

func (op *RenameOp) Apply(row map[string]any, headers *[]string) error {
	// Find and rename in headers (only once)
	if !op.applied {
		found := false

		for i, h := range *headers {
			if h == op.OldName {
				(*headers)[i] = op.NewName
				found = true

				break
			}
		}

		if !found {
			return fmt.Errorf("column %q not found for rename", op.OldName)
		}

		op.applied = true
	}

	// Rename in row data
	if val, ok := row[op.OldName]; ok {
		delete(row, op.OldName)
		row[op.NewName] = val
	}

	return nil
}

// DropOp removes columns
type DropOp struct {
	Columns []string
	applied bool
}

func (op *DropOp) Apply(row map[string]any, headers *[]string) error {
	dropSet := make(map[string]bool)
	for _, col := range op.Columns {
		dropSet[col] = true
	}

	// Remove from headers (only once)
	if !op.applied {
		newHeaders := make([]string, 0, len(*headers))
		for _, h := range *headers {
			if !dropSet[h] {
				newHeaders = append(newHeaders, h)
			}
		}

		*headers = newHeaders
		op.applied = true
	}

	// Remove from row
	for _, col := range op.Columns {
		delete(row, col)
	}

	return nil
}

// KeepOp keeps only specified columns
type KeepOp struct {
	Columns []string
	applied bool
}

func (op *KeepOp) Apply(row map[string]any, headers *[]string) error {
	keepSet := make(map[string]bool)
	for _, col := range op.Columns {
		keepSet[col] = true
	}

	// Filter headers to only kept columns (preserving order from spec, only once)
	if !op.applied {
		*headers = append([]string{}, op.Columns...)
		op.applied = true
	}

	// Remove non-kept columns from row
	for key := range row {
		if !keepSet[key] {
			delete(row, key)
		}
	}

	return nil
}

// ParseDateOp parses a date column with a specific format
type ParseDateOp struct {
	Column       string
	Format       string
	Replacements []struct{ Old, New string }
}

func (op *ParseDateOp) Apply(row map[string]any, headers *[]string) error {
	val, ok := row[op.Column]
	if !ok || val == nil {
		return nil
	}

	strVal, ok := val.(string)
	if !ok {
		return nil
	}

	// Apply replacements before parsing
	for _, r := range op.Replacements {
		strVal = strings.ReplaceAll(strVal, r.Old, r.New)
	}

	t, err := time.Parse(op.Format, strVal)
	if err != nil {
		return fmt.Errorf("parsing date %q with format %q: %w", strVal, op.Format, err)
	}

	row[op.Column] = t.Format("2006-01-02 15:04:05")

	return nil
}

// DefaultOp sets a default value for NULL/empty values
type DefaultOp struct {
	Column       string
	DefaultValue any
}

func (op *DefaultOp) Apply(row map[string]any, headers *[]string) error {
	val, ok := row[op.Column]
	if !ok || val == nil || val == "" {
		row[op.Column] = op.DefaultValue
	}

	return nil
}

// CleanOp applies a pipeline of value transformations to a column
type CleanOp struct {
	Column string
	SubOps []CleanSubOp
}

func (op *CleanOp) Apply(row map[string]any, headers *[]string) error {
	val, ok := row[op.Column]
	if !ok || val == nil {
		return nil
	}

	// Convert to string for cleaning
	strVal := fmt.Sprintf("%v", val)

	var err error
	for _, subOp := range op.SubOps {
		strVal, err = subOp.Apply(strVal)
		if err != nil {
			return fmt.Errorf("cleaning column %q: %w", op.Column, err)
		}
	}

	row[op.Column] = strVal

	return nil
}

// CleanSubOp represents a sub-operation within a clean pipeline
type CleanSubOp interface {
	Apply(value string) (string, error)
}

// StripOp removes specified characters
type StripOp struct {
	Chars string
}

func (op *StripOp) Apply(value string) (string, error) {
	for _, ch := range op.Chars {
		value = strings.ReplaceAll(value, string(ch), "")
	}

	return value, nil
}

// ReplaceOp performs string replacement
type ReplaceOp struct {
	Old string
	New string
}

func (op *ReplaceOp) Apply(value string) (string, error) {
	return strings.ReplaceAll(value, op.Old, op.New), nil
}

// TrimOp trims whitespace
type TrimOp struct{}

func (op *TrimOp) Apply(value string) (string, error) {
	return strings.TrimSpace(value), nil
}

// LowerOp converts to lowercase
type LowerOp struct{}

func (op *LowerOp) Apply(value string) (string, error) {
	return strings.ToLower(value), nil
}

// UpperOp converts to uppercase
type UpperOp struct{}

func (op *UpperOp) Apply(value string) (string, error) {
	return strings.ToUpper(value), nil
}

// ToDecimalOp converts to decimal
type ToDecimalOp struct{}

func (op *ToDecimalOp) Apply(value string) (string, error) {
	f, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return "", fmt.Errorf("cannot convert %q to decimal: %w", value, err)
	}

	return strconv.FormatFloat(f, 'f', -1, 64), nil
}

// ToIntOp converts to integer
type ToIntOp struct{}

func (op *ToIntOp) Apply(value string) (string, error) {
	f, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return "", fmt.Errorf("cannot convert %q to integer: %w", value, err)
	}

	return strconv.FormatInt(int64(f), 10), nil
}

// ToTextOp converts to text (identity for strings)
type ToTextOp struct{}

func (op *ToTextOp) Apply(value string) (string, error) {
	return value, nil
}

// RegexReplaceOp performs regex substitution
type RegexReplaceOp struct {
	Pattern     string
	Replacement string
	compiled    *regexp.Regexp
}

func (op *RegexReplaceOp) Apply(value string) (string, error) {
	if op.compiled == nil {
		var err error

		op.compiled, err = regexp.Compile(op.Pattern)
		if err != nil {
			return "", fmt.Errorf("invalid regex %q: %w", op.Pattern, err)
		}
	}

	return op.compiled.ReplaceAllString(value, op.Replacement), nil
}

// FilterOp filters rows based on a predicate
type FilterOp struct {
	Predicate Predicate
}

func (op *FilterOp) Apply(row map[string]any, headers *[]string) error {
	// FilterOp is handled specially in the transformer
	return nil
}

// ShouldKeep returns true if the row matches the filter predicate
func (op *FilterOp) ShouldKeep(row map[string]any) (bool, error) {
	return op.Predicate.Evaluate(row)
}

// Predicate represents a filter condition
type Predicate interface {
	Evaluate(row map[string]any) (bool, error)
}

// NotEmptyPred checks if a column is not NULL/empty
type NotEmptyPred struct {
	Column string
}

func (p *NotEmptyPred) Evaluate(row map[string]any) (bool, error) {
	val, ok := row[p.Column]
	if !ok || val == nil {
		return false, nil
	}

	if str, ok := val.(string); ok {
		return strings.TrimSpace(str) != "", nil
	}

	return true, nil
}

// MatchesPred checks if a column matches a regex
type MatchesPred struct {
	Column   string
	Pattern  string
	compiled *regexp.Regexp
}

func (p *MatchesPred) Evaluate(row map[string]any) (bool, error) {
	if p.compiled == nil {
		var err error

		p.compiled, err = regexp.Compile(p.Pattern)
		if err != nil {
			return false, fmt.Errorf("invalid regex %q: %w", p.Pattern, err)
		}
	}

	val, ok := row[p.Column]
	if !ok || val == nil {
		return false, nil
	}

	return p.compiled.MatchString(fmt.Sprintf("%v", val)), nil
}

// EqPred checks if a column equals a value
type EqPred struct {
	Column string
	Value  any
}

func (p *EqPred) Evaluate(row map[string]any) (bool, error) {
	val, ok := row[p.Column]
	if !ok || val == nil {
		return p.Value == nil, nil
	}

	return fmt.Sprintf("%v", val) == fmt.Sprintf("%v", p.Value), nil
}

// GtPred checks if a column is greater than a numeric value
type GtPred struct {
	Column string
	Value  float64
}

func (p *GtPred) Evaluate(row map[string]any) (bool, error) {
	val, ok := row[p.Column]
	if !ok || val == nil {
		return false, nil
	}

	var numVal float64

	switch v := val.(type) {
	case float64:
		numVal = v
	case int64:
		numVal = float64(v)
	case int:
		numVal = float64(v)
	case string:
		var err error

		numVal, err = strconv.ParseFloat(v, 64)
		if err != nil {
			return false, nil
		}
	default:
		return false, nil
	}

	return numVal > p.Value, nil
}

// AndPred combines predicates with AND
type AndPred struct {
	Predicates []Predicate
}

func (p *AndPred) Evaluate(row map[string]any) (bool, error) {
	for _, pred := range p.Predicates {
		result, err := pred.Evaluate(row)
		if err != nil {
			return false, err
		}

		if !result {
			return false, nil
		}
	}

	return true, nil
}

// OrPred combines predicates with OR
type OrPred struct {
	Predicates []Predicate
}

func (p *OrPred) Evaluate(row map[string]any) (bool, error) {
	for _, pred := range p.Predicates {
		result, err := pred.Evaluate(row)
		if err != nil {
			return false, err
		}

		if result {
			return true, nil
		}
	}

	return false, nil
}

// NotPred negates a predicate
type NotPred struct {
	Predicate Predicate
}

func (p *NotPred) Evaluate(row map[string]any) (bool, error) {
	result, err := p.Predicate.Evaluate(row)
	if err != nil {
		return false, err
	}

	return !result, nil
}

// EmptyPred checks if a column is NULL/empty
type EmptyPred struct {
	Column string
}

func (p *EmptyPred) Evaluate(row map[string]any) (bool, error) {
	val, ok := row[p.Column]
	if !ok || val == nil {
		return true, nil
	}

	if str, ok := val.(string); ok {
		return strings.TrimSpace(str) == "", nil
	}

	return false, nil
}

// NePred checks if a column does not equal a value
type NePred struct {
	Column string
	Value  any
}

func (p *NePred) Evaluate(row map[string]any) (bool, error) {
	val, ok := row[p.Column]
	if !ok || val == nil {
		return p.Value != nil, nil
	}

	return fmt.Sprintf("%v", val) != fmt.Sprintf("%v", p.Value), nil
}

// LtPred checks if a column is less than a numeric value
type LtPred struct {
	Column string
	Value  float64
}

func (p *LtPred) Evaluate(row map[string]any) (bool, error) {
	val, ok := row[p.Column]
	if !ok || val == nil {
		return false, nil
	}

	var numVal float64

	switch v := val.(type) {
	case float64:
		numVal = v
	case int64:
		numVal = float64(v)
	case int:
		numVal = float64(v)
	case string:
		var err error

		numVal, err = strconv.ParseFloat(v, 64)
		if err != nil {
			return false, nil
		}
	default:
		return false, nil
	}

	return numVal < p.Value, nil
}

// GePred checks if a column is greater than or equal to a numeric value
type GePred struct {
	Column string
	Value  float64
}

func (p *GePred) Evaluate(row map[string]any) (bool, error) {
	val, ok := row[p.Column]
	if !ok || val == nil {
		return false, nil
	}

	var numVal float64

	switch v := val.(type) {
	case float64:
		numVal = v
	case int64:
		numVal = float64(v)
	case int:
		numVal = float64(v)
	case string:
		var err error

		numVal, err = strconv.ParseFloat(v, 64)
		if err != nil {
			return false, nil
		}
	default:
		return false, nil
	}

	return numVal >= p.Value, nil
}

// LePred checks if a column is less than or equal to a numeric value
type LePred struct {
	Column string
	Value  float64
}

func (p *LePred) Evaluate(row map[string]any) (bool, error) {
	val, ok := row[p.Column]
	if !ok || val == nil {
		return false, nil
	}

	var numVal float64

	switch v := val.(type) {
	case float64:
		numVal = v
	case int64:
		numVal = float64(v)
	case int:
		numVal = float64(v)
	case string:
		var err error

		numVal, err = strconv.ParseFloat(v, 64)
		if err != nil {
			return false, nil
		}
	default:
		return false, nil
	}

	return numVal <= p.Value, nil
}
