package driverv2_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	genericmongo "github.com/tophergopher/genericmongo/driverv2"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
)

// oldestFirst sorts by age, so a test can show an option reached the driver
// by which document came back.
var oldestFirst = bson.M{"age": -1}

func TestInsertOneAndFindOne(t *testing.T) {
	t.Parallel()
	ctx := deadline(t)
	users := usersWith(t)

	res, err := users.InsertOne(ctx, ada)
	require.NoError(t, err, "the insert the test reads back")
	assert.Equal(t, ada.ID, res.InsertedID, "the result is the driver's, holding the document's own _id")

	got, err := users.FindOne(ctx, bson.M{"_id": ada.ID})
	require.NoError(t, err, "the inserted document must be found")
	assert.Equal(t, ada, got, "FindOne returns the document that was inserted")

	_, err = users.InsertOne(ctx, ada)
	assert.True(t, mongo.IsDuplicateKeyError(err), "the driver's duplicate-key error comes back as it is")
}

func TestFindOneTakesOptions(t *testing.T) {
	t.Parallel()
	users := usersWith(t, ada, bob, cy)

	got, err := users.FindOne(deadline(t), bson.M{}, options.FindOne().SetSort(oldestFirst))
	require.NoError(t, err, "one of the three users must be found")
	assert.Equal(t, bob, got, "the sort option chooses which document FindOne returns")
}

func TestInsertManyTakesASliceOfDocuments(t *testing.T) {
	t.Parallel()
	ctx := deadline(t)
	users := usersWith(t)

	res, err := users.InsertMany(ctx, []user{ada, bob, cy})
	require.NoError(t, err, "the insert the test counts")
	assert.Len(t, res.InsertedIDs, 3, "every document in the slice is inserted")

	_, err = users.InsertMany(ctx, []user{ada, {ID: "dee"}}, options.InsertMany().SetOrdered(false))
	assert.True(t, mongo.IsDuplicateKeyError(err), "the driver's duplicate-key error comes back as it is")
	_, err = users.FindOne(ctx, bson.M{"_id": "dee"})
	assert.NoError(t, err, "the unordered option stores the document after the one that failed")

	_, err = users.InsertMany(ctx, nil)
	assert.ErrorIs(t, err, mongo.ErrEmptySlice, "the driver's error for nothing to insert comes back as it is")
}

func TestReplaceOne(t *testing.T) {
	t.Parallel()
	ctx := deadline(t)
	users := usersWith(t, ada)
	renamed := user{ID: ada.ID, Name: "Countess", Age: ada.Age}

	res, err := users.ReplaceOne(ctx, bson.M{"_id": ada.ID}, renamed)
	require.NoError(t, err, "the replacement the test reads back")
	assert.EqualValues(t, 1, res.MatchedCount, "the result is the driver's")
	got, err := users.FindOne(ctx, bson.M{"_id": ada.ID})
	require.NoError(t, err, "the replaced document must be found")
	assert.Equal(t, renamed, got, "the stored document is the replacement")

	res, err = users.ReplaceOne(ctx, bson.M{"_id": bob.ID}, bob, options.Replace().SetUpsert(true))
	require.NoError(t, err, "a replacement that matches nothing is no error")
	assert.EqualValues(t, 1, res.UpsertedCount, "the upsert option inserts the replacement")
}

func TestFindOneAndUpdate(t *testing.T) {
	t.Parallel()
	ctx := deadline(t)
	users := usersWith(t, ada)
	birthday := bson.M{"$inc": bson.M{"age": 1}}

	before, err := users.FindOneAndUpdate(ctx, bson.M{"_id": ada.ID}, birthday)
	require.NoError(t, err, "the user must be found and updated")
	assert.Equal(t, ada, before, "the document as it was before the update, as the driver returns")

	after, err := users.FindOneAndUpdate(ctx, bson.M{"_id": ada.ID}, birthday,
		options.FindOneAndUpdate().SetReturnDocument(options.After))
	require.NoError(t, err, "the user must be found and updated again")
	assert.Equal(t, ada.Age+2, after.Age, "the return-document option gives the document after both updates")
}

func TestFindOneAndReplace(t *testing.T) {
	t.Parallel()
	ctx := deadline(t)
	users := usersWith(t, ada)
	renamed := user{ID: ada.ID, Name: "Countess", Age: ada.Age}

	before, err := users.FindOneAndReplace(ctx, bson.M{"_id": ada.ID}, renamed)
	require.NoError(t, err, "the user must be found and replaced")
	assert.Equal(t, ada, before, "the document as it was before the replacement, as the driver returns")

	after, err := users.FindOneAndReplace(ctx, bson.M{"_id": ada.ID}, ada,
		options.FindOneAndReplace().SetReturnDocument(options.After))
	require.NoError(t, err, "the user must be found and replaced again")
	assert.Equal(t, ada, after, "the return-document option gives the replacement")
}

func TestFindOneAndDelete(t *testing.T) {
	t.Parallel()
	ctx := deadline(t)
	users := usersWith(t, ada, bob, cy)

	got, err := users.FindOneAndDelete(ctx, bson.M{}, options.FindOneAndDelete().SetSort(oldestFirst))
	require.NoError(t, err, "one of the three users must be found and deleted")
	assert.Equal(t, bob, got, "the sort option chooses which document is deleted and returned")

	_, err = users.FindOne(ctx, bson.M{"_id": bob.ID})
	assert.ErrorIs(t, err, mongo.ErrNoDocuments, "the returned document is gone")
}

func TestNoMatchIsTheDriversError(t *testing.T) {
	t.Parallel()
	ctx := deadline(t)
	users := usersWith(t, ada)
	nobody := bson.M{"_id": "nobody"}

	reads := map[string]func() (user, error){
		"FindOne":          func() (user, error) { return users.FindOne(ctx, nobody) },
		"FindOneAndDelete": func() (user, error) { return users.FindOneAndDelete(ctx, nobody) },
		"FindOneAndUpdate": func() (user, error) {
			return users.FindOneAndUpdate(ctx, nobody, bson.M{"$set": bson.M{"age": 1}})
		},
		"FindOneAndReplace": func() (user, error) { return users.FindOneAndReplace(ctx, nobody, bob) },
	}
	for name, read := range reads {
		t.Run(name, func(t *testing.T) {
			got, err := read()
			assert.ErrorIs(t, err, mongo.ErrNoDocuments, "a caller's check for the driver's error still matches")
			assert.Zero(t, got, "no document comes with the error")
		})
	}
}

func TestDecodeFailureReturnsTheZeroValue(t *testing.T) {
	t.Parallel()
	anyone := bson.M{}

	reads := map[string]func(*testing.T, *genericmongo.Collection[user]) (user, error){
		"FindOne": func(t *testing.T, users *genericmongo.Collection[user]) (user, error) {
			return users.FindOne(deadline(t), anyone)
		},
		"FindOneAndDelete": func(t *testing.T, users *genericmongo.Collection[user]) (user, error) {
			return users.FindOneAndDelete(deadline(t), anyone)
		},
		"FindOneAndUpdate": func(t *testing.T, users *genericmongo.Collection[user]) (user, error) {
			return users.FindOneAndUpdate(deadline(t), anyone, bson.M{"$set": bson.M{"name": "Eve"}})
		},
		"FindOneAndReplace": func(t *testing.T, users *genericmongo.Collection[user]) (user, error) {
			return users.FindOneAndReplace(deadline(t), anyone, ada)
		},
		"Cursor.Decode": func(t *testing.T, users *genericmongo.Collection[user]) (user, error) {
			cur, err := users.Find(deadline(t), anyone)
			require.NoError(t, err, "the find itself must succeed")
			defer cur.Close(deadline(t))
			require.True(t, cur.Next(deadline(t)), "the cursor must reach the document")
			return cur.Decode()
		},
	}
	for name, read := range reads {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := read(t, genericmongo.New[user](misfiled(t)))

			var decodeErr *bson.DecodeError
			assert.ErrorAs(t, err, &decodeErr, "the driver's decode error comes back as it is")
			assert.Zero(t, got, "a document that failed to decode is not returned half filled")
		})
	}
}

func TestDecodeFailureReturnsANilPointer(t *testing.T) {
	t.Parallel()
	ctx := deadline(t)
	users := genericmongo.New[*user](misfiled(t))

	var decodeErr *bson.DecodeError
	got, err := users.FindOne(ctx, bson.M{})
	require.ErrorAs(t, err, &decodeErr, "a string cannot be decoded as an age")
	assert.Nil(t, got, "FindOne gives no pointer to a half-filled document")

	cur, err := users.Find(ctx, bson.M{})
	require.NoError(t, err, "the find itself must succeed")
	defer cur.Close(ctx)
	require.True(t, cur.Next(ctx), "the cursor must reach the document")
	got, err = cur.Decode()
	require.ErrorAs(t, err, &decodeErr, "a string cannot be decoded as an age")
	assert.Nil(t, got, "the cursor gives no pointer to a half-filled document")
}

func TestDocumentsOfEveryKind(t *testing.T) {
	t.Parallel()
	t.Run("struct", func(t *testing.T) {
		t.Parallel()
		readBack(t, ada)
	})
	t.Run("pointer", func(t *testing.T) {
		t.Parallel()
		want := ada
		readBack(t, &want)
	})
	t.Run("map", func(t *testing.T) {
		t.Parallel()
		readBack(t, bson.M{"_id": "ada", "name": "Ada"})
	})
}

// readBack stores one document in a collection of its type, and reads it
// through each typed read.
func readBack[T any](t *testing.T, document T) {
	ctx := deadline(t)
	docs := genericmongo.New[T](driverCollection(t))
	_, err := docs.InsertMany(ctx, []T{document})
	require.NoError(t, err, "the insert the test reads back")

	found, err := docs.FindOne(ctx, bson.M{})
	require.NoError(t, err, "the inserted document must be found")
	assert.Equal(t, document, found, "FindOne returns the document as its type")

	cur, err := docs.Find(ctx, bson.M{})
	require.NoError(t, err, "the find the test reads")
	defer cur.Close(ctx)
	require.True(t, cur.Next(ctx), "the cursor must reach the document")
	decoded, err := cur.Decode()
	require.NoError(t, err, "the document must decode as its type")
	assert.Equal(t, document, decoded, "the cursor's Decode returns the document as its type")

	cur, err = docs.Find(ctx, bson.M{})
	require.NoError(t, err, "the find the test reads")
	all, err := cur.All(ctx)
	require.NoError(t, err, "the document must decode as its type")
	assert.Equal(t, []T{document}, all, "All returns the documents as a slice of their type")

	none, err := docs.FindOne(ctx, bson.M{"_id": "nobody"})
	assert.ErrorIs(t, err, mongo.ErrNoDocuments, "no document matches")
	assert.Zero(t, none, "no document comes with the error, whatever its type")
}

func TestCloneKeepsTheTypeAndTakesOptions(t *testing.T) {
	t.Parallel()
	ctx := deadline(t)
	users := usersWith(t, ada)

	// The driver reports an unacknowledged write in the result, whatever the
	// server, so the option shows on a standalone server and a replica set.
	// The write itself is still sent and stored.
	unacknowledged := options.Collection().SetWriteConcern(writeconcern.Unacknowledged())
	clone := users.Clone(unacknowledged)

	got, err := clone.FindOne(ctx, bson.M{"_id": ada.ID})
	require.NoError(t, err, "the clone reads the same collection")
	assert.Equal(t, ada, got, "the clone's documents have the original's type")

	res, err := clone.InsertOne(ctx, bob)
	require.NoError(t, err, "an unacknowledged write is no error")
	assert.False(t, res.Acknowledged, "the clone has the options it was given")
	res, err = users.InsertOne(ctx, cy)
	require.NoError(t, err, "the original's write must succeed")
	assert.True(t, res.Acknowledged, "the original keeps its own options")
}

func TestTypedMethodsPassOnTheCallersContext(t *testing.T) {
	t.Parallel()
	users := usersWith(t, ada, bob)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	anyone := bson.M{}

	calls := map[string]func() error{
		"FindOne": func() error {
			_, err := users.FindOne(ctx, anyone)
			return err
		},
		"FindOneAndDelete": func() error {
			_, err := users.FindOneAndDelete(ctx, anyone)
			return err
		},
		"FindOneAndUpdate": func() error {
			_, err := users.FindOneAndUpdate(ctx, anyone, bson.M{"$set": bson.M{"age": 1}})
			return err
		},
		"FindOneAndReplace": func() error {
			_, err := users.FindOneAndReplace(ctx, anyone, cy)
			return err
		},
		"Find": func() error {
			_, err := users.Find(ctx, anyone)
			return err
		},
		"InsertOne": func() error {
			_, err := users.InsertOne(ctx, cy)
			return err
		},
		"InsertMany": func() error {
			_, err := users.InsertMany(ctx, []user{cy})
			return err
		},
		"ReplaceOne": func() error {
			_, err := users.ReplaceOne(ctx, anyone, cy)
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			assert.ErrorIs(t, call(), context.Canceled, "a caller's cancellation must stop the call")
		})
	}
}

func TestDriverMethodsAreUnchanged(t *testing.T) {
	t.Parallel()
	ctx := deadline(t)
	users := usersWith(t, ada, bob, cy)

	updated, err := users.UpdateOne(ctx, bson.M{"_id": ada.ID}, bson.M{"$set": bson.M{"age": 37}})
	require.NoError(t, err, "UpdateOne is the driver's")
	assert.EqualValues(t, 1, updated.ModifiedCount, "one user is a year older")

	deleted, err := users.DeleteOne(ctx, bson.M{"_id": cy.ID})
	require.NoError(t, err, "DeleteOne is the driver's")
	assert.EqualValues(t, 1, deleted.DeletedCount, "one user is deleted")

	n, err := users.CountDocuments(ctx, bson.M{})
	require.NoError(t, err, "CountDocuments is the driver's")
	assert.EqualValues(t, 2, n, "two users are left")
}
