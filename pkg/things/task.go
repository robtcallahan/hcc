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
        COALESCE(t.title, ''),
        COALESCE(t.notes, ''),
        COALESCE(p.uuid, ''),
        COALESCE(TRIM(p.title), ''),
        t.startDate
    FROM TMTask t
    LEFT JOIN TMTask p ON t.project = p.uuid
    WHERE t.type = 0
        AND t.status = 0
        AND COALESCE(t.trashed, 0) = 0
        AND t.startDate IS NOT NULL
        AND t.startDate <= ?
    ORDER BY t.todayIndexReferenceDate DESC,
             t.todayIndex ASC,
             t.uuid ASC
`

func (c *Client) GetToday(ctx context.Context, date time.Time) ([]Task, error) {
	rows, err := c.db.QueryContext(ctx, todayQuery, encodeDate(date))
	if err != nil {
		return nil, fmt.Errorf("GetToday query failed: %w", err)
	}
	defer rows.Close()

	tasks := make([]Task, 0)

	for rows.Next() {
		var task Task
		var packedDate int
		if err := rows.Scan(&task.ID, &task.Title, &task.Notes, &task.ProjectID, &task.ProjectName, &packedDate); err != nil {
			return nil, fmt.Errorf("GetToday scan failed: %w", err)
		}

		task.ScheduledDate = decodeDate(packedDate, date.Location())
		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetToday rows.Err() failed: %w", err)
	}

	return tasks, nil
}
