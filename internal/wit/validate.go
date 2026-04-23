package wit

import "fmt"

type typeVisitState uint8

const (
	typeVisiting typeVisitState = iota + 1
	typeValidated
)

type typeValidator struct {
	states map[*Type]typeVisitState
	visits int
}

func newTypeValidator() *typeValidator {
	return &typeValidator{states: make(map[*Type]typeVisitState)}
}

func validateFile(f *File) error {
	if f == nil {
		return invalidAST("file is nil")
	}
	validator := newTypeValidator()
	for i, iface := range f.Interfaces {
		path := fmt.Sprintf("interfaces[%d]", i)
		if iface == nil {
			return invalidAST("%s is nil", path)
		}
		if iface.Name == "" {
			return invalidAST("%s.name is empty", path)
		}
		for j, use := range iface.Uses {
			usePath := fmt.Sprintf("%s.uses[%d]", path, j)
			if use.From == "" {
				return invalidAST("%s.from is empty", usePath)
			}
			for k, name := range use.Names {
				if name == "" {
					return invalidAST("%s.names[%d] is empty", usePath, k)
				}
			}
		}
		for j := range iface.Types {
			if err := validateTypeDecl(fmt.Sprintf("%s.types[%d]", path, j), &iface.Types[j], validator); err != nil {
				return err
			}
		}
		for j := range iface.Funcs {
			if err := validateFunc(fmt.Sprintf("%s.funcs[%d]", path, j), &iface.Funcs[j], validator); err != nil {
				return err
			}
		}
	}
	for i, world := range f.Worlds {
		path := fmt.Sprintf("worlds[%d]", i)
		if world == nil {
			return invalidAST("%s is nil", path)
		}
		if world.Name == "" {
			return invalidAST("%s.name is empty", path)
		}
		for j, name := range world.Imports {
			if name == "" {
				return invalidAST("%s.imports[%d] is empty", path, j)
			}
		}
		for j := range world.Exports {
			if err := validateFunc(fmt.Sprintf("%s.exports[%d]", path, j), &world.Exports[j], validator); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateTypeDecl(path string, td *TypeDecl, validator *typeValidator) error {
	if td.Name == "" {
		return invalidAST("%s.name is empty", path)
	}
	kinds := 0
	if td.Alias != nil {
		kinds++
	}
	if td.Record != nil {
		kinds++
	}
	if td.Variant != nil {
		kinds++
	}
	if kinds != 1 {
		return invalidAST("%s: exactly one of alias, record, or variant must be set", path)
	}
	switch {
	case td.Alias != nil:
		return validator.validateType(path+".alias", td.Alias)
	case td.Record != nil:
		for i := range td.Record.Fields {
			fieldPath := fmt.Sprintf("%s.record.fields[%d]", path, i)
			field := &td.Record.Fields[i]
			if field.Name == "" {
				return invalidAST("%s.name is empty", fieldPath)
			}
			if err := validator.validateType(fieldPath+".type", &field.Type); err != nil {
				return err
			}
		}
	case td.Variant != nil:
		for i := range td.Variant.Cases {
			casePath := fmt.Sprintf("%s.variant.cases[%d]", path, i)
			variantCase := &td.Variant.Cases[i]
			if variantCase.Name == "" {
				return invalidAST("%s.name is empty", casePath)
			}
			if variantCase.Payload != nil {
				if err := validator.validateType(casePath+".payload", variantCase.Payload); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func validateFunc(path string, fn *Func, validator *typeValidator) error {
	if fn.Name == "" {
		return invalidAST("%s.name is empty", path)
	}
	for i := range fn.Params {
		paramPath := fmt.Sprintf("%s.params[%d]", path, i)
		param := &fn.Params[i]
		if param.Name == "" {
			return invalidAST("%s.name is empty", paramPath)
		}
		if err := validator.validateType(paramPath+".type", &param.Type); err != nil {
			return err
		}
	}
	if fn.Returns != nil {
		return validator.validateType(path+".returns", fn.Returns)
	}
	return nil
}

func (v *typeValidator) validateType(path string, t *Type) error {
	switch v.states[t] {
	case typeVisiting:
		return invalidAST("%s: type contains a cycle", path)
	case typeValidated:
		return nil
	}
	v.states[t] = typeVisiting
	v.visits++

	if err := v.validateTypeContents(path, t); err != nil {
		delete(v.states, t)
		return err
	}
	v.states[t] = typeValidated
	return nil
}

func (v *typeValidator) validateTypeContents(path string, t *Type) error {
	switch t.Kind {
	case "builtin":
		if !isBuiltin(t.Name) {
			return invalidAST("%s: unsupported builtin type %q", path, t.Name)
		}
		if hasTypeFieldsOutsideName(t) {
			return invalidAST("%s: builtin type has incompatible fields", path)
		}
	case "named":
		if t.Name == "" {
			return invalidAST("%s: named type requires name", path)
		}
		if hasTypeFieldsOutsideName(t) {
			return invalidAST("%s: named type has incompatible fields", path)
		}
	case "list", "option":
		if t.Inner == nil {
			return invalidAST("%s: %s type requires inner", path, t.Kind)
		}
		if t.Name != "" || t.Tuple != nil || t.OK != nil || t.Err != nil || t.HasOK || t.HasErr {
			return invalidAST("%s: %s type has incompatible fields", path, t.Kind)
		}
		return v.validateType(path+".inner", t.Inner)
	case "tuple":
		if t.Name != "" || t.Inner != nil || t.OK != nil || t.Err != nil || t.HasOK || t.HasErr {
			return invalidAST("%s: tuple type has incompatible fields", path)
		}
		for i := range t.Tuple {
			if err := v.validateType(fmt.Sprintf("%s.tuple[%d]", path, i), &t.Tuple[i]); err != nil {
				return err
			}
		}
	case "result":
		if t.Name != "" || t.Inner != nil || t.Tuple != nil {
			return invalidAST("%s: result type has incompatible fields", path)
		}
		if t.HasOK != (t.OK != nil) {
			return invalidAST("%s: result HasOK does not match OK", path)
		}
		if t.HasErr != (t.Err != nil) {
			return invalidAST("%s: result HasErr does not match Err", path)
		}
		if t.OK != nil {
			if err := v.validateType(path+".ok", t.OK); err != nil {
				return err
			}
		}
		if t.Err != nil {
			if err := v.validateType(path+".err", t.Err); err != nil {
				return err
			}
		}
	default:
		return invalidAST("%s: unknown type kind %q", path, t.Kind)
	}
	return nil
}

func hasTypeFieldsOutsideName(t *Type) bool {
	return t.Inner != nil || t.Tuple != nil || t.OK != nil || t.Err != nil || t.HasOK || t.HasErr
}

func invalidAST(format string, args ...any) error {
	return fmt.Errorf("invalid AST: "+format, args...)
}
