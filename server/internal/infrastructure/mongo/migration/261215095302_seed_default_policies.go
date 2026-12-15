package migration

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// SeedDefaultPolicies inserts the default `free`, `team` and `admin` policies
// (mirroring production) so that policy limits can be exercised in environments
// that have an empty `policy` collection, such as development.
//
// It is idempotent and never overwrites: a policy that already exists is left
// untouched, so running it on production is a no-op.
func SeedDefaultPolicies(ctx context.Context, c DBClient) error {
	col := c.WithCollection("policy").Client()

	policies := []bson.M{
		{
			"id":                    "free",
			"name":                  "Free plan",
			"membercount":           int64(2),
			"publishedprojectcount": int64(1),
			"assetstoragesize":      int64(1073741824),
			"datasetschemacount":    int64(10),
			"datasetcount":          int64(300),
			"layercount":            int64(300),
			"customDomainCount":     int64(0),
		},
		{
			"id":                 "team",
			"name":               "Team plan",
			"assetstoragesize":   int64(107374182400),
			"datasetschemacount": int64(10),
			"datasetcount":       int64(300),
			"layercount":         int64(1000),
			"customDomainCount":  int64(5),
		},
		{
			"id":   "admin",
			"name": "Admin",
		},
	}

	for _, p := range policies {
		res, err := col.UpdateOne(ctx,
			bson.M{"id": p["id"]},
			bson.M{"$setOnInsert": p},
			options.Update().SetUpsert(true),
		)
		if err != nil {
			return fmt.Errorf("failed to seed policy %v: %w", p["id"], err)
		}
		fmt.Printf("[migration] SeedDefaultPolicies: policy %v inserted=%t\n", p["id"], res.UpsertedCount > 0)
	}
	return nil
}
