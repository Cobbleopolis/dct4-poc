package pubsub

import (
	"context"
	"encoding/json"
	"strings"

	"entgo.io/ent/entc/gen"
	"github.com/cobbleopolis/dragoncontimer/ent"
	"github.com/cobbleopolis/dragoncontimer/ent/schema"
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
		var ann schema.SubscriptionAnnotation
		if err := json.Unmarshal(b, &ann); err != nil {
			return err
		}
		for _, ev := range ann.Events {
			fieldName := strings.ToLower(node.Name[:1]) + node.Name[1:] + ev

			var args ast.ArgumentDefinitionList = ast.ArgumentDefinitionList{}
			// if strings.ToLower(ev) == "updated" {
			// 	args = ast.ArgumentDefinitionList{
			// 		{
			// 			Name: "id",
			// 			Type: ast.NamedType("ID", nil),
			// 		},
			// 	}
			// }

			fields = append(fields, &ast.FieldDefinition{
				Name:      fieldName,
				Type:      ast.NonNullNamedType(node.Name, nil),
				Arguments: args,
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

func PublishOnOp[T any](op ent.Op, broker *Broker[T]) ent.Hook {
	return func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			val, err := next.Mutate(ctx, m)
			if err != nil {
				return nil, err
			}
			if m.Op().Is(op) {
				if item, ok := val.(T); ok {
					broker.Publish(item)
				}
			}
			return val, nil
		})
	}
}
