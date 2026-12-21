package schema

import (
	"encoding/json"
	"strings"

	"entgo.io/ent/entc/gen"
	"github.com/vektah/gqlparser/v2/ast"
)

func SubscriptionSchemaHook(graph *gen.Graph, s *ast.Schema) error {
	var fields ast.FieldList
	for _, node := range graph.Nodes {
		raw, ok := node.Annotations["SubscriptionAnnotation"]
		if !ok {
			continue
		}
		b, err := json.Marshal(raw)
		if err != nil {
			return err
		}
		var ann SubscriptionAnnotation
		if err := json.Unmarshal(b, &ann); err != nil {
			return err
		}
		for _, ev := range ann.Events {
			fieldName := strings.ToLower(node.Name[:1]) + node.Name[1:] + ev
			fields = append(fields, &ast.FieldDefinition{
				Name: fieldName,
				Type: ast.NonNullNamedType(node.Name, nil),
			})
		}
	}
	if len(fields) == 0 {
		return nil
	}

	sub, ok := s.Types["Subscription"]
	if !ok {
		sub = &ast.Definition{
			Kind: ast.Object,
			Name: "Subscription",
		}
		s.Types["Subscription"] = sub
	}
	sub.Fields = append(sub.Fields, fields...)
	return nil
}
