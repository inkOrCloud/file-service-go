package schema

import (
	"context"
	ent2 "file-service-go/ent"
	"file-service-go/ent/hook"
	"file-service-go/ent/intercept"
	"fmt"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
)

type TimeMixin struct {
	mixin.Schema
}

func (TimeMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Time("create_time").Immutable(),
		field.Time("update_time").Default(time.Now),
		field.Time("delete_time").Nillable().Optional(),
	}
}

const SkipSoftDeleteKey = "skip_soft_delete"

func (m TimeMixin) Interceptors() []ent.Interceptor {
	return []ent.Interceptor{
		intercept.TraverseFunc(func(ctx context.Context, query intercept.Query) error {
			if skip, _ := ctx.Value(SkipSoftDeleteKey).(bool); skip {
				return nil
			}
			m.ignoreDeleteEntity(query)
			return nil
		}),
	}
}

func (m TimeMixin) Hooks() []ent.Hook {
	return []ent.Hook{
		hook.On(
			func(next ent.Mutator) ent.Mutator {
				return ent.MutateFunc(func(ctx context.Context, mutation ent.Mutation) (ent.Value, error) {
					if skip, _ := ctx.Value(SkipSoftDeleteKey).(bool); skip {
						return next.Mutate(ctx, mutation)
					}
					mutationX, ok := mutation.(interface {
						SetOp(ent.Op)
						Client() *ent2.Client
						SetDeleteTime(time.Time)
						SetUpdateTime(time.Time)
						SetCreateTime(time.Time)
						WhereP(...func(*sql.Selector))
					})
					if !ok {
						return nil, fmt.Errorf("unexpected mutation type %T", mutation)
					}
					var op = mutation.Op()
					switch {
					case op.Is(ent.OpDelete) || op.Is(ent.OpDeleteOne):
						mutationX.SetDeleteTime(time.Now())
						mutationX.SetOp(ent.OpUpdate)
						return mutationX.Client().Mutate(ctx, mutation)
					case op.Is(ent.OpCreate):
						mutationX.SetCreateTime(time.Now())
						mutationX.SetUpdateTime(time.Now())
					case op.Is(ent.OpUpdate) || op.Is(ent.OpUpdateOne):
						mutationX.SetUpdateTime(time.Now())
						m.ignoreDeleteEntity(mutationX)
					}
					return next.Mutate(ctx, mutation)
				})
			},
			ent.OpDelete|ent.OpDeleteOne|ent.OpUpdateOne|ent.OpUpdate|ent.OpCreate),
	}
}

func (m TimeMixin) ignoreDeleteEntity(w interface{ WhereP(...func(*sql.Selector)) }) {
	w.WhereP(sql.FieldIsNull("delete_time"))
}
