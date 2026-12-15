package migration

import (
	"context"
	"testing"

	"github.com/reearth/reearthx/mongox"
	"github.com/reearth/reearthx/mongox/mongotest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
)

func TestSeedDefaultPolicies(t *testing.T) {
	ctx := context.Background()
	db := mongotest.Connect(t)(t)
	c := mongox.NewClientWithDatabase(db)
	col := db.Collection("policy")

	// An existing, customised policy must not be overwritten.
	_, err := col.InsertOne(ctx, bson.M{"id": "free", "name": "Custom", "publishedprojectcount": int64(5)})
	require.NoError(t, err)

	require.NoError(t, SeedDefaultPolicies(ctx, c))
	// idempotent
	require.NoError(t, SeedDefaultPolicies(ctx, c))

	n, err := col.CountDocuments(ctx, bson.M{})
	require.NoError(t, err)
	assert.Equal(t, int64(3), n)

	var free bson.M
	require.NoError(t, col.FindOne(ctx, bson.M{"id": "free"}).Decode(&free))
	assert.Equal(t, "Custom", free["name"])
	assert.Equal(t, int64(5), free["publishedprojectcount"])

	var team bson.M
	require.NoError(t, col.FindOne(ctx, bson.M{"id": "team"}).Decode(&team))
	assert.Equal(t, "Team plan", team["name"])
}
