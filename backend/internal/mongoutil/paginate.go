package mongoutil

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// PageResult meniru bentuk JSON dari Illuminate\Pagination\LengthAwarePaginator
// (subset field yang relevan untuk client Android), supaya response API tetap
// kompatibel dengan yang sudah dikonsumsi aplikasi Android.
type PageResult struct {
	CurrentPage int   `json:"current_page"`
	Data        any   `json:"data"`
	PerPage     int   `json:"per_page"`
	Total       int64 `json:"total"`
	LastPage    int   `json:"last_page"`
}

// Paginate menjalankan Find dengan skip/limit + hitungan total, padanan dari
// Model::paginate($perPage) di Eloquent. `page` dan `perPage` minimal 1.
func Paginate(ctx context.Context, coll *mongo.Collection, filter bson.M, page, perPage int, sort bson.D) (*PageResult, []bson.M, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}

	total, err := coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, nil, err
	}

	findOpts := options.Find().
		SetSkip(int64((page - 1) * perPage)).
		SetLimit(int64(perPage))
	if sort != nil {
		findOpts.SetSort(sort)
	}

	cursor, err := coll.Find(ctx, filter, findOpts)
	if err != nil {
		return nil, nil, err
	}
	defer cursor.Close(ctx)

	var rows []bson.M
	if err := cursor.All(ctx, &rows); err != nil {
		return nil, nil, err
	}

	lastPage := int((total + int64(perPage) - 1) / int64(perPage))
	if lastPage < 1 {
		lastPage = 1
	}

	return &PageResult{
		CurrentPage: page,
		PerPage:     perPage,
		Total:       total,
		LastPage:    lastPage,
	}, rows, nil
}
