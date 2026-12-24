package things

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

func TestGetToday(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Things Database.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`CREATE TABLE TMTask (
		uuid TEXT PRIMARY KEY, title TEXT, notes TEXT, project TEXT,
		type INTEGER, status INTEGER, trashed INTEGER, startDate INTEGER,
		todayIndexReferenceDate INTEGER, todayIndex INTEGER
	)`)
	if err != nil {
		t.Fatal(err)
	}

	loc := time.FixedZone("EST", -5*60*60)
	today := time.Date(2026, 12, 24, 12, 0, 0, 0, loc)
	packed := encodeDate(today)
	earlier := encodeDate(today.AddDate(0, 0, -1))
	later := encodeDate(today.AddDate(0, 0, 1))

	_, err = db.Exec(`INSERT INTO TMTask VALUES
		('p1', 'Personal ', NULL, NULL, 1, 0, 0, NULL, NULL, NULL),
		('p2', 'Other', NULL, NULL, 1, 0, 0, NULL, NULL, NULL),
		('a', 'Today', NULL, 'p1', 0, 0, 0, ?, ?, 1),
		('b', 'Overdue', 'note', 'p2', 0, 0, NULL, ?, ?, 2),
		('c', 'Unassigned', NULL, NULL, 0, 0, 0, ?, ?, 3),
		('d', 'Later', NULL, 'p1', 0, 0, 0, ?, ?, 4),
		('e', 'Done', NULL, 'p1', 0, 3, 0, ?, ?, 5),
		('f', 'Trash', NULL, 'p1', 0, 0, 1, ?, ?, 6),
		('g', 'Anytime', NULL, 'p1', 0, 0, 0, NULL, ?, 7)`,
		packed, packed, earlier, packed, packed, packed,
		later, packed, packed, packed, packed, packed, packed)
	if err != nil {
		t.Fatal(err)
	}

	client, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	tasks, err := client.GetToday(context.Background(), today)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 3 {
		t.Fatalf("expected 3 tasks, got %v", tasks)
	}
	if tasks[0].ID != "a" || tasks[0].ProjectName != "Personal" ||
		tasks[1].ID != "b" || tasks[1].Notes != "note" ||
		tasks[2].ID != "c" || tasks[2].ProjectID != "" {
		t.Fatalf("unexpected tasks: %+v", tasks)
	}
	wantDate := time.Date(2026, 12, 23, 0, 0, 0, 0, loc)
	if !tasks[1].ScheduledDate.Equal(wantDate) {
		t.Fatalf("expected %v, got %v", wantDate, tasks[1].ScheduledDate)
	}
	if _, err := client.db.Exec("DELETE FROM TMTask"); err == nil {
		t.Fatal("expected read-only database to reject writes")
	}
}
