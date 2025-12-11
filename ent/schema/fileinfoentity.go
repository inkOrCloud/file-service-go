package schema

import (
	"fmt"

	filev1 "buf.build/gen/go/oj-demo/oj-demo-proto/protocolbuffers/go/oj/demo/file/v1"
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// FileInfoEntity holds the schema definition for the FileInfoEntity entity.
type FileInfoEntity struct {
	ent.Schema
}

// Fields of the FileInfoEntity.
func (FileInfoEntity) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Positive(),
		field.String("filename"),
		field.Int32("user_id"),
		field.Int64("size").Positive(),
		field.String("path"),
		field.String("mime_type"),
		field.Bytes("hash").Unique(),
		field.Int32("hash_type").
			Default(int32(filev1.HashType_HASH_TYPE_UNSPECIFIED)).
			Validate(func(i int32) error {
				if _, ok := filev1.HashType_name[i]; !ok {
					return fmt.Errorf("invalid hash type: %d", i)
				}
				return nil
			}),
		field.String("token"),
	}
}

func (FileInfoEntity) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("hash"),
		index.Fields("user_id"),
	}
}

func (FileInfoEntity) Mixin() []ent.Mixin {
	return []ent.Mixin{
		TimeMixin{},
	}
}
