package integration_test

import (
	"fmt"
	"testing"

	"github.com/tophergopher/genericmongo"
	"go.mongodb.org/mongo-driver/mongo"
)

// benchUsers returns n users with ids that no other call to it returns, so
// that a benchmark can insert them again and again.
func benchUsers(n int, batch int) []user {
	users := make([]user, n)
	for i := range users {
		users[i] = user{ID: fmt.Sprintf("%d-%d", batch, i), Name: "Ada", Age: 36}
	}
	return users
}

// memoryCursor returns a driver cursor over n users, held in memory so that
// reading it needs no server.
func memoryCursor(b *testing.B, n int) *mongo.Cursor {
	b.Helper()
	docs := make([]any, n)
	for i, u := range benchUsers(n, 0) {
		docs[i] = u
	}
	cur, err := mongo.NewCursorFromDocuments(docs, nil, nil)
	if err != nil {
		b.Fatalf("a cursor over users must be built: %v", err)
	}
	return cur
}

func BenchmarkCursorDecode(b *testing.B) {
	b.Run("typed", func(b *testing.B) {
		cur := genericmongo.NewCursor[user](memoryCursor(b, b.N))
		b.ReportAllocs()
		b.ResetTimer()
		for cur.Next(b.Context()) {
			if _, err := cur.Decode(); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("driver", func(b *testing.B) {
		cur := memoryCursor(b, b.N)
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

func BenchmarkCursorAll(b *testing.B) {
	for _, n := range []int{1, 100, 10000} {
		b.Run(fmt.Sprintf("typed/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				cur := genericmongo.NewCursor[user](memoryCursor(b, n))
				b.StartTimer()
				if _, err := cur.All(b.Context()); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(fmt.Sprintf("driver/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				cur := memoryCursor(b, n)
				b.StartTimer()
				var all []user
				if err := cur.All(b.Context(), &all); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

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
