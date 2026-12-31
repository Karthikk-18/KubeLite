package main

import (
	"fmt"
	"os"
)

type Task struct {
	ID        string
	Name      string
	DependsOn []string
	Status    string
}

type Pipeline struct {
	Name  string
	Tasks []Task
}

func main() {
	pipeline := Pipeline{
		Name: "ML Training Pipeline",
		Tasks: []Task{
			{
				ID:     "task-1",
				Name:   "load dataset",
				Status: "Pending",
			},
			{
				ID:        "task-2",
				Name:      "Prepare data",
				DependsOn: []string{"task-1"},
				Status:    "Pending",
			},
			{
				ID:        "task-3",
				Name:      "Train-model",
				DependsOn: []string{"task-2"},
				Status:    "Pending",
			},
			{
				ID:        "task-4",
				Name:      "Evaluate model",
				DependsOn: []string{"task-3"},
				Status:    "Pending",
			},
		},
	}

	file, err := loadDataset()
	if err != nil {
		fmt.Println("No such file exists")
		return
	}
	defer file.Close()

	fmt.Println("DataSet loaded succussfully")

	fmt.Println("Pipeline: ", pipeline.Name)

	for _, task := range pipeline.Tasks {
		fmt.Println("Task: ", task.Name)
		fmt.Println("DependsOn: ", task.DependsOn)
		fmt.Println("Status: ", task.Status)
	}
}

func loadDataset() (*os.File, error) {
	file, err := os.Open("Data.csv")
	if err != nil {
		return nil, err
	}
	return file, nil
}
