package dsl

import (
	"fmt"
	"os"
)

// Transformer holds transformations for a specific target
type Transformer struct {
	Target     string // sheet/table name, or "*" for all
	Operations []Operation
}

// Spec represents a parsed DSL specification
type Spec struct {
	Transformers []*Transformer
}

// EvalError represents an evaluation error with location
type EvalError struct {
	Message string
	Line    int
	Column  int
}

func (e *EvalError) Error() string {
	return fmt.Sprintf("line %d, column %d: %s", e.Line, e.Column, e.Message)
}

// ParseSpec parses a DSL specification from a string
func ParseSpec(input string) (*Spec, error) {
	blocks, err := ParseFile(input)
	if err != nil {
		return nil, err
	}

	spec := &Spec{}

	for _, block := range blocks {
		transformer, err := evalTransformBlock(block)
		if err != nil {
			return nil, err
		}

		spec.Transformers = append(spec.Transformers, transformer)
	}

	return spec, nil
}

// LoadSpecFile loads and parses a DSL specification from a file
func LoadSpecFile(path string) (*Spec, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading spec file: %w", err)
	}

	return ParseSpec(string(content))
}

func evalTransformBlock(block *TransformBlock) (*Transformer, error) {
	transformer := &Transformer{Target: block.Target}

	for _, stmt := range block.Statements {
		ops, err := evalStatement(stmt)
		if err != nil {
			return nil, err
		}

		transformer.Operations = append(transformer.Operations, ops...)
	}

	return transformer, nil
}

func evalStatement(stmt Stmt) ([]Operation, error) {
	switch s := stmt.(type) {
	case *Pipeline:
		return evalPipeline(s)
	case *DropStmt:
		return []Operation{&DropOp{Columns: s.Columns}}, nil
	case *KeepStmt:
		return []Operation{&KeepOp{Columns: s.Columns}}, nil
	case *FilterStmt:
		pred, err := evalPredicateExpr(s.Predicate)
		if err != nil {
			return nil, err
		}

		return []Operation{&FilterOp{Predicate: pred}}, nil
	default:
		return nil, &EvalError{
			Message: fmt.Sprintf("unknown statement type: %T", stmt),
			Line:    stmt.Line(),
			Column:  stmt.Column(),
		}
	}
}

func evalPipeline(pipeline *Pipeline) ([]Operation, error) {
	column := pipeline.ColumnName

	var ops []Operation

	// Collect CleanSubOps and other operations
	var (
		cleanSubOps []CleanSubOp
		finalRename *RenameOp
	)

	for _, op := range pipeline.Ops {
		switch o := op.(type) {
		case *StripPipeOp:
			cleanSubOps = append(cleanSubOps, &StripOp{Chars: o.Chars})

		case *ReplacePipeOp:
			cleanSubOps = append(cleanSubOps, &ReplaceOp{Old: o.Old, New: o.New})

		case *TrimPipeOp:
			cleanSubOps = append(cleanSubOps, &TrimOp{})

		case *LowerPipeOp:
			cleanSubOps = append(cleanSubOps, &LowerOp{})

		case *UpperPipeOp:
			cleanSubOps = append(cleanSubOps, &UpperOp{})

		case *ToDecimalPipeOp:
			cleanSubOps = append(cleanSubOps, &ToDecimalOp{})

		case *ToIntPipeOp:
			cleanSubOps = append(cleanSubOps, &ToIntOp{})

		case *ToTextPipeOp:
			cleanSubOps = append(cleanSubOps, &ToTextOp{})

		case *RegexReplacePipeOp:
			cleanSubOps = append(cleanSubOps, &RegexReplaceOp{
				Pattern:     o.Pattern,
				Replacement: o.Replacement,
			})

		case *ParseDatePipeOp:
			// Flush any pending clean operations before parse-date
			if len(cleanSubOps) > 0 {
				ops = append(ops, &CleanOp{Column: column, SubOps: cleanSubOps})
				cleanSubOps = nil
			}

			// Convert to the eval package's replacement type
			var replacements []struct{ Old, New string }
			for _, r := range o.Replacements {
				replacements = append(replacements, struct{ Old, New string }{Old: r.Old, New: r.New})
			}

			ops = append(ops, &ParseDateOp{
				Column:       column,
				Format:       o.Format,
				Replacements: replacements,
			})

		case *DefaultPipeOp:
			// Flush any pending clean operations before default
			if len(cleanSubOps) > 0 {
				ops = append(ops, &CleanOp{Column: column, SubOps: cleanSubOps})
				cleanSubOps = nil
			}

			ops = append(ops, &DefaultOp{
				Column:       column,
				DefaultValue: o.Value,
			})

		case *RenamePipeOp:
			// Rename should be last
			finalRename = &RenameOp{OldName: column, NewName: o.NewName}

		default:
			return nil, &EvalError{
				Message: fmt.Sprintf("unknown pipeline operation: %T", op),
				Line:    op.Line(),
				Column:  op.Column(),
			}
		}
	}

	// Flush any remaining clean operations
	if len(cleanSubOps) > 0 {
		ops = append(ops, &CleanOp{Column: column, SubOps: cleanSubOps})
	}

	// Add rename at the end
	if finalRename != nil {
		ops = append(ops, finalRename)
	}

	return ops, nil
}

func evalPredicateExpr(expr PredicateExpr) (Predicate, error) {
	switch e := expr.(type) {
	case *ColumnPredExpr:
		return evalColumnPredicate(e)

	case *AndPredExpr:
		left, err := evalPredicateExpr(e.Left)
		if err != nil {
			return nil, err
		}

		right, err := evalPredicateExpr(e.Right)
		if err != nil {
			return nil, err
		}

		return &AndPred{Predicates: []Predicate{left, right}}, nil

	case *OrPredExpr:
		left, err := evalPredicateExpr(e.Left)
		if err != nil {
			return nil, err
		}

		right, err := evalPredicateExpr(e.Right)
		if err != nil {
			return nil, err
		}

		return &OrPred{Predicates: []Predicate{left, right}}, nil

	case *NotPredExpr:
		pred, err := evalPredicateExpr(e.Predicate)
		if err != nil {
			return nil, err
		}

		return &NotPred{Predicate: pred}, nil

	default:
		return nil, &EvalError{
			Message: fmt.Sprintf("unknown predicate expression: %T", expr),
			Line:    expr.Line(),
			Column:  expr.Column(),
		}
	}
}

func evalColumnPredicate(expr *ColumnPredExpr) (Predicate, error) {
	column := expr.ColumnName

	switch expr.Operator {
	case "is":
		switch expr.Value {
		case "empty":
			return &EmptyPred{Column: column}, nil
		case "nonempty":
			return &NotEmptyPred{Column: column}, nil
		default:
			return nil, &EvalError{
				Message: fmt.Sprintf("unknown is-predicate: %v", expr.Value),
				Line:    expr.Line(),
				Column:  expr.Column(),
			}
		}

	case "==":
		return &EqPred{Column: column, Value: expr.Value}, nil

	case "!=":
		return &NePred{Column: column, Value: expr.Value}, nil

	case ">":
		val, err := toFloat64(expr.Value)
		if err != nil {
			return nil, &EvalError{
				Message: fmt.Sprintf("expected numeric value for >: %v", expr.Value),
				Line:    expr.Line(),
				Column:  expr.Column(),
			}
		}

		return &GtPred{Column: column, Value: val}, nil

	case "<":
		val, err := toFloat64(expr.Value)
		if err != nil {
			return nil, &EvalError{
				Message: fmt.Sprintf("expected numeric value for <: %v", expr.Value),
				Line:    expr.Line(),
				Column:  expr.Column(),
			}
		}

		return &LtPred{Column: column, Value: val}, nil

	case ">=":
		val, err := toFloat64(expr.Value)
		if err != nil {
			return nil, &EvalError{
				Message: fmt.Sprintf("expected numeric value for >=: %v", expr.Value),
				Line:    expr.Line(),
				Column:  expr.Column(),
			}
		}

		return &GePred{Column: column, Value: val}, nil

	case "<=":
		val, err := toFloat64(expr.Value)
		if err != nil {
			return nil, &EvalError{
				Message: fmt.Sprintf("expected numeric value for <=: %v", expr.Value),
				Line:    expr.Line(),
				Column:  expr.Column(),
			}
		}

		return &LePred{Column: column, Value: val}, nil

	case "matches":
		pattern, ok := expr.Value.(string)
		if !ok {
			return nil, &EvalError{
				Message: fmt.Sprintf("expected string pattern for matches: %v", expr.Value),
				Line:    expr.Line(),
				Column:  expr.Column(),
			}
		}

		return &MatchesPred{Column: column, Pattern: pattern}, nil

	default:
		return nil, &EvalError{
			Message: fmt.Sprintf("unknown operator: %s", expr.Operator),
			Line:    expr.Line(),
			Column:  expr.Column(),
		}
	}
}

func toFloat64(v any) (float64, error) {
	switch val := v.(type) {
	case float64:
		return val, nil
	case int:
		return float64(val), nil
	case int64:
		return float64(val), nil
	default:
		return 0, fmt.Errorf("cannot convert %T to float64", v)
	}
}

// GetTransformer returns the transformer for a given sheet name
// Returns nil if no transformer matches
func (s *Spec) GetTransformer(sheetName string) *Transformer {
	var wildcard *Transformer

	for _, t := range s.Transformers {
		if t.Target == sheetName {
			return t
		}

		if t.Target == "*" {
			wildcard = t
		}
	}

	return wildcard
}

// ApplyToRow applies the transformer's operations to a single row
// Returns (keepRow, error) - keepRow is false if the row should be filtered out
func (t *Transformer) ApplyToRow(row map[string]any, headers *[]string) (bool, error) {
	for _, op := range t.Operations {
		if filterOp, ok := op.(*FilterOp); ok {
			keep, err := filterOp.ShouldKeep(row)
			if err != nil {
				return false, err
			}

			if !keep {
				return false, nil
			}
		} else {
			if err := op.Apply(row, headers); err != nil {
				return false, err
			}
		}
	}

	return true, nil
}
