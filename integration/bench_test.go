package integration_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/tophergopher/genericmongo"
	"go.mongodb.org/mongo-driver/mongo"
)

// benchUsers returns n users whose ids are unique within the batch. Calls with
// different batch numbers return different ids.
func benchUsers(n int, batch int) []user {
	users := make([]user, n)
	for i := range users {
		users[i] = user{ID: fmt.Sprintf("%d-%d", batch, i), Name: "Ada", Age: 36}
	}
	return users
}

// memoryDocs returns n users as the documents of a memory cursor.
func memoryDocs(n int) []any {
	docs := make([]any, n)
	for i, u := range benchUsers(n, 0) {
		docs[i] = u
	}
	return docs
}

// memoryCursor returns a driver cursor over docs, held in memory so that
// reading it needs no server.
func memoryCursor(b *testing.B, docs []any) *mongo.Cursor {
	b.Helper()
	cur, err := mongo.NewCursorFromDocuments(docs, nil, nil)
	if err != nil {
		b.Fatalf("a cursor over users must be built: %v", err)
	}
	return cur
}

func BenchmarkCursorDecode(b *testing.B) {
	b.Run("typed", func(b *testing.B) {
		cur := genericmongo.NewCursor[user](memoryCursor(b, memoryDocs(b.N)))
		defer cur.Close(context.Background())
		b.ReportAllocs()
		b.ResetTimer()
		for cur.Next(b.Context()) {
			if _, err := cur.Decode(); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("driver", func(b *testing.B) {
		cur := memoryCursor(b, memoryDocs(b.N))
		defer cur.Close(context.Background())
		b.ReportAllocs()
		b.ResetTimer()
		for cur.Next(b.Context()) {
			var u user
			if err := cur.Decode(&u); err != nil {
				b.Fatal(err)
			}
		}
	})
}

// BenchmarkCursorAll times building the memory cursor as well as reading it,
// in both the typed and the driver numbers, so the difference between them is
// the library's cost.
func BenchmarkCursorAll(b *testing.B) {
	for _, n := range []int{1, 100, 10000} {
		docs := memoryDocs(n)
		b.Run(fmt.Sprintf("typed/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				cur := genericmongo.NewCursor[user](memoryCursor(b, docs))
				if _, err := cur.All(b.Context()); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(fmt.Sprintf("driver/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				cur := memoryCursor(b, docs)
				var all []user
				if err := cur.All(b.Context(), &all); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkInsertMany times the round trip to the server in both the typed and
// the driver numbers, so the difference between them is the library's copy.
// The collection grows over the iterations, and both sides grow it alike.
func BenchmarkInsertMany(b *testing.B) {
	for _, n := range []int{1, 100, 1000} {
		b.Run(fmt.Sprintf("typed/%d", n), func(b *testing.B) {
			coll := driverCollection(b)
			typed := genericmongo.New[user](coll)
			b.ReportAllocs()
			batch := 0
			for b.Loop() {
				b.StopTimer()
				batch++
				users := benchUsers(n, batch)
				b.StartTimer()
				if _, err := typed.InsertMany(b.Context(), users); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(fmt.Sprintf("driver/%d", n), func(b *testing.B) {
			coll := driverCollection(b)
			b.ReportAllocs()
			batch := 0
			for b.Loop() {
				b.StopTimer()
				batch++
				docs := make([]any, n)
				for i, u := range benchUsers(n, batch) {
					docs[i] = u
				}
				b.StartTimer()
				if _, err := coll.InsertMany(b.Context(), docs); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
