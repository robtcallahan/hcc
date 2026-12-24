package things

import (
	"context"
	"fmt"
	"time"
)

type Task struct {
	ID            string    `json:"id"`
	Title         string    `json:"title"`
	Notes         string    `json:"notes"`
	ProjectID     string    `json:"project_id"`
	ProjectName   string    `json:"project_name"`
	ScheduledDate time.Time `json:"scheduled_date"`
}

const DateLayout = "20060102"
const todayQuery = `
    SELECT
        t.uuid,
        t.title,
        COALESCE(t.notes, ''),
        p.uuid,
        TRIM(p.title),
        t.startDate
    FROM TMTask t
    JOIN TMTask p ON t.project = p.uuid
    WHERE p.uuid = ?
        AND t.type = 0
        AND t.status = 0
        AND COALESCE(t.trashed, 0) = 0
        AND t.startDate IS NOT NULL
        AND t.startDate <= ?
    ORDER BY t.todayIndexReferenceDate DESC,
             t.todayIndex ASC
`

func (c *Client) GetToday(ctx context.Context, projectID string, date time.Time) ([]Task, error) {
	rows, err := c.db.QueryContext(ctx, todayQuery, projectID, encodeDate(date))
	if err != nil {
		return nil, fmt.Errorf("GetToday query failed: %w", err)
	}
	defer rows.Close()

	var tasks []Task
	var tmpDate int

	for rows.Next() {
		var task Task
		rows.Scan(&task.ID, &task.Title, &task.Notes, &task.ProjectID, &task.ProjectName, &tmpDate)

		task.ScheduledDate = decodeDate(tmpDate, time.Now().Location())
		tasks = append(tasks, task)
	}

	if rows.Err() != nil {
		return nil, fmt.Errorf("GetToday rows.Err() failed: %w", err)
	}

	return tasks, nil
}
