package main

import (
	"fmt"
	"os"
	"encoding/csv"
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

	records, err := loadDataset()
	if err != nil {
		fmt.Println("Failed to load Dataset: \n", err)
		return
	}

	fmt.Println("DataSet loaded succussfully")

	for i, row := range records {
		fmt.Printf("Row %d: %v\n", i, row)
	}

	fmt.Println("Pipeline: ", pipeline.Name)

	for _, task := range pipeline.Tasks {
		fmt.Println("Task: ", task.Name)
		fmt.Println("DependsOn: ", task.DependsOn)
		fmt.Println("Status: ", task.Status)
	}
}

func loadDataset() ([][]string, error) {
	file, err := os.Open("Data.csv")
	if err != nil {
		return nil, err
	}
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return records, nil
}
