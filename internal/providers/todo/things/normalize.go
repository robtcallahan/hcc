package things

import (
	"github.com/robtcallahan/hcc/internal/providers/todo"
	thingsclient "github.com/robtcallahan/hcc/pkg/things"
)

func normalizeTasks(tasks []thingsclient.Task) []todo.Project {
	projects := make([]todo.Project, 0)
	projectIndex := make(map[string]int)

	for _, task := range tasks {
		index, exists := projectIndex[task.ProjectID]

		if !exists {
			index = len(projects)
			projectIndex[task.ProjectID] = index

			name := task.ProjectName
			if name == "" {
				name = "No project"
			}

			projects = append(projects, todo.Project{
				ID:   task.ProjectID,
				Name: name,
			})
		}

		projects[index].Tasks = append(projects[index].Tasks, todo.Task{
			ID:            task.ID,
			Title:         task.Title,
			Notes:         task.Notes,
			ScheduledDate: task.ScheduledDate,
		})
	}

	return projects
}
