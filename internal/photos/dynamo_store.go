package photos

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// DynamoAPI is the part of the AWS client we use, so tests can fake it.
type DynamoAPI interface {
	GetItem(context.Context, *dynamodb.GetItemInput, ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error)
	PutItem(context.Context, *dynamodb.PutItemInput, ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error)
	DeleteItem(context.Context, *dynamodb.DeleteItemInput, ...func(*dynamodb.Options)) (*dynamodb.DeleteItemOutput, error)
	Scan(context.Context, *dynamodb.ScanInput, ...func(*dynamodb.Options)) (*dynamodb.ScanOutput, error)
}

type DynamoStore struct {
	client DynamoAPI
	table  string
}

var _ Store = (*DynamoStore)(nil)

func NewDynamoStore(client DynamoAPI, table string) *DynamoStore {
	return &DynamoStore{client: client, table: table}
}

func (s *DynamoStore) key(id string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{"id": &types.AttributeValueMemberS{Value: id}}
}

// List scans the table. Fine for hundreds of photos;
// a theme index (GSI) is the upgrade path at larger scale.
func (s *DynamoStore) List(ctx context.Context, theme string) ([]Photo, error) {
	out := []Photo{}
	pages := dynamodb.NewScanPaginator(s.client, &dynamodb.ScanInput{TableName: aws.String(s.table)})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("dynamo scan: %w", err)
		}
		var batch []Photo
		if err := attributevalue.UnmarshalListOfMaps(page.Items, &batch); err != nil {
			return nil, fmt.Errorf("dynamo unmarshal: %w", err)
		}
		for _, p := range batch {
			if theme == "" || p.Theme == theme {
				out = append(out, p)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (s *DynamoStore) Get(ctx context.Context, id string) (Photo, error) {
	res, err := s.client.GetItem(ctx, &dynamodb.GetItemInput{TableName: aws.String(s.table), Key: s.key(id)})
	if err != nil {
		return Photo{}, fmt.Errorf("dynamo get %s: %w", id, err)
	}
	if res.Item == nil {
		return Photo{}, ErrNotFound
	}
	var p Photo
	if err := attributevalue.UnmarshalMap(res.Item, &p); err != nil {
		return Photo{}, fmt.Errorf("dynamo unmarshal: %w", err)
	}
	return p, nil
}

// put writes a photo only if the condition holds; a failed condition returns condErr.
func (s *DynamoStore) put(ctx context.Context, p Photo, condition string, condErr error) error {
	item, err := attributevalue.MarshalMap(p)
	if err != nil {
		return fmt.Errorf("dynamo marshal: %w", err)
	}
	_, err = s.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(s.table),
		Item:                item,
		ConditionExpression: aws.String(condition),
	})
	var ccf *types.ConditionalCheckFailedException
	if errors.As(err, &ccf) {
		return condErr
	}
	if err != nil {
		return fmt.Errorf("dynamo put %s: %w", p.ID, err)
	}
	return nil
}

func (s *DynamoStore) Create(ctx context.Context, p Photo) error {
	return s.put(ctx, p, "attribute_not_exists(id)", ErrAlreadyExists)
}

func (s *DynamoStore) Update(ctx context.Context, p Photo) error {
	return s.put(ctx, p, "attribute_exists(id)", ErrNotFound)
}

func (s *DynamoStore) Delete(ctx context.Context, id string) error {
	_, err := s.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName:           aws.String(s.table),
		Key:                 s.key(id),
		ConditionExpression: aws.String("attribute_exists(id)"),
	})
	var ccf *types.ConditionalCheckFailedException
	if errors.As(err, &ccf) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("dynamo delete %s: %w", id, err)
	}
	return nil
}
