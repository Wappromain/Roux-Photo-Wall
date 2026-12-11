package photos

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// fakeDynamo mimics the DynamoDB calls we use, including condition checks.
type fakeDynamo struct {
	items    map[string]map[string]types.AttributeValue
	failWith error
}

func newFakeDynamo() *fakeDynamo {
	return &fakeDynamo{items: map[string]map[string]types.AttributeValue{}}
}

func idOf(m map[string]types.AttributeValue) string {
	return m["id"].(*types.AttributeValueMemberS).Value
}

func conditionFails(cond string, exists bool) bool {
	return (cond == "attribute_not_exists(id)" && exists) ||
		(cond == "attribute_exists(id)" && !exists)
}

func (f *fakeDynamo) GetItem(_ context.Context, in *dynamodb.GetItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
	if f.failWith != nil {
		return nil, f.failWith
	}
	return &dynamodb.GetItemOutput{Item: f.items[idOf(in.Key)]}, nil
}

func (f *fakeDynamo) PutItem(_ context.Context, in *dynamodb.PutItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
	if f.failWith != nil {
		return nil, f.failWith
	}
	id := idOf(in.Item)
	_, exists := f.items[id]
	if conditionFails(aws.ToString(in.ConditionExpression), exists) {
		return nil, &types.ConditionalCheckFailedException{}
	}
	f.items[id] = in.Item
	return &dynamodb.PutItemOutput{}, nil
}

func (f *fakeDynamo) DeleteItem(_ context.Context, in *dynamodb.DeleteItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.DeleteItemOutput, error) {
	if f.failWith != nil {
		return nil, f.failWith
	}
	id := idOf(in.Key)
	_, exists := f.items[id]
	if conditionFails(aws.ToString(in.ConditionExpression), exists) {
		return nil, &types.ConditionalCheckFailedException{}
	}
	delete(f.items, id)
	return &dynamodb.DeleteItemOutput{}, nil
}

func (f *fakeDynamo) Scan(_ context.Context, _ *dynamodb.ScanInput, _ ...func(*dynamodb.Options)) (*dynamodb.ScanOutput, error) {
	if f.failWith != nil {
		return nil, f.failWith
	}
	out := &dynamodb.ScanOutput{}
	for _, item := range f.items {
		out.Items = append(out.Items, item)
	}
	return out, nil
}

func TestDynamoCreateGetRoundTrip(t *testing.T) {
	s, ctx := NewDynamoStore(newFakeDynamo(), "t"), context.Background()
	p := samplePhoto("p1", "christmas")
	if err := s.Create(ctx, p); err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := s.Get(ctx, "p1")
	if err != nil || got != p {
		t.Errorf("got %+v, %v; want %+v", got, err, p)
	}
}

func TestDynamoErrorsMapToStoreErrors(t *testing.T) {
	s, ctx := NewDynamoStore(newFakeDynamo(), "t"), context.Background()
	_ = s.Create(ctx, samplePhoto("p1", "christmas"))

	if _, err := s.Get(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get missing: %v", err)
	}
	if err := s.Create(ctx, samplePhoto("p1", "christmas")); !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("Create duplicate: %v", err)
	}
	if err := s.Update(ctx, samplePhoto("missing", "christmas")); !errors.Is(err, ErrNotFound) {
		t.Errorf("Update missing: %v", err)
	}
	if err := s.Delete(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete missing: %v", err)
	}
}

func TestDynamoUpdateAndDelete(t *testing.T) {
	s, ctx := NewDynamoStore(newFakeDynamo(), "t"), context.Background()
	p := samplePhoto("p1", "christmas")
	_ = s.Create(ctx, p)
	p.Caption = "Updated"
	if err := s.Update(ctx, p); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got, _ := s.Get(ctx, "p1"); got.Caption != "Updated" {
		t.Errorf("caption = %q", got.Caption)
	}
	if err := s.Delete(ctx, "p1"); err != nil {
		t.Errorf("Delete: %v", err)
	}
}

func TestDynamoListFiltersByTheme(t *testing.T) {
	s, ctx := NewDynamoStore(newFakeDynamo(), "t"), context.Background()
	_ = s.Create(ctx, samplePhoto("a", "christmas"))
	_ = s.Create(ctx, samplePhoto("b", "Views of the City"))
	if got, _ := s.List(ctx, "christmas"); len(got) != 1 {
		t.Errorf("themed: got %d, want 1", len(got))
	}
	if got, _ := s.List(ctx, ""); len(got) != 2 {
		t.Errorf("all: got %d, want 2", len(got))
	}
}

func TestDynamoClientFailuresAreReturned(t *testing.T) {
	fake := newFakeDynamo()
	fake.failWith = errors.New("aws down")
	s, ctx := NewDynamoStore(fake, "t"), context.Background()

	if _, err := s.List(ctx, ""); err == nil {
		t.Error("List: expected error")
	}
	if _, err := s.Get(ctx, "x"); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("Get: got %v", err)
	}
	if err := s.Create(ctx, samplePhoto("x", "c")); err == nil {
		t.Error("Create: expected error")
	}
	if err := s.Update(ctx, samplePhoto("x", "c")); err == nil {
		t.Error("Update: expected error")
	}
	if err := s.Delete(ctx, "x"); err == nil {
		t.Error("Delete: expected error")
	}
}
