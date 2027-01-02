package things

import (
	"context"
	"database/sql"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/robtcallahan/hcc/internal/providers/todo"
	thingsclient "github.com/robtcallahan/hcc/pkg/things"
)

func TestNormalizeTasks(t *testing.T) {
	date := time.Date(2027, time.January, 2, 0, 0, 0, 0, time.UTC)
	got := normalizeTasks([]thingsclient.Task{
		{ID: "a", Title: "First", Notes: "Note", ProjectID: "p1", ProjectName: "Personal", ScheduledDate: date},
		{ID: "b", Title: "Second", ScheduledDate: date},
		{ID: "c", Title: "Third", ProjectID: "p1", ProjectName: "Personal", ScheduledDate: date},
	})
	want := []todo.Project{
		{ID: "p1", Name: "Personal", Tasks: []todo.Task{
			{ID: "a", Title: "First", Notes: "Note", ScheduledDate: date},
			{ID: "c", Title: "Third", ScheduledDate: date},
		}},
		{Name: "No project", Tasks: []todo.Task{{ID: "b", Title: "Second", ScheduledDate: date}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("normalizeTasks = %+v; want %+v", got, want)
	}
	if got := normalizeTasks(nil); got == nil || len(got) != 0 {
		t.Errorf("expected non-nil empty projects, got %#v", got)
	}
}

func TestProviderGetToday(t *testing.T) {
	path := filepath.Join(t.TempDir(), "things.sqlite")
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
	date := time.Date(2027, time.January, 2, 0, 0, 0, 0, time.UTC)
	packed := date.Year()<<16 | int(date.Month())<<12 | date.Day()<<7
	_, err = db.Exec(`INSERT INTO TMTask VALUES
		('p1', 'Project', NULL, NULL, 1, 0, 0, NULL, NULL, NULL),
		('a', 'Task', 'Note', 'p1', 0, 0, 0, ?, ?, 1),
		('b', 'Done', NULL, 'p1', 0, 3, 0, ?, ?, 2)`, packed, packed, packed, packed)
	if err != nil {
		t.Fatal(err)
	}
	p, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	got, err := p.GetToday(context.Background(), date)
	want := []todo.Project{{ID: "p1", Name: "Project", Tasks: []todo.Task{
		{ID: "a", Title: "Task", Notes: "Note", ScheduledDate: date},
	}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("GetToday = %+v, %v; want %+v", got, err, want)
	}
}

func TestProviderMissingDatabase(t *testing.T) {
	p, err := New(filepath.Join(t.TempDir(), "missing.sqlite"))
	if p != nil || err == nil {
		t.Fatalf("New = %v, %v; want database error", p, err)
	}
}

func TestProviderClosedDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "things.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("CREATE TABLE fixture (id INTEGER)"); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	p, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	if got, err := p.GetToday(context.Background(), time.Now()); got != nil || err == nil {
		t.Fatalf("GetToday = %v, %v; want closed database error", got, err)
	}
}
