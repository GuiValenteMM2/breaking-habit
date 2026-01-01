package persistance

import (
	"encoding/json"
	"os"

	api "github.com/GuiValenteMM2/breaking-habit/api"
)

func CreateHabit(habitParams api.Habit) string {

	fileSlice := ListHabits()

	newSlice := append(fileSlice, habitParams)
	newSliceJson, err := json.Marshal(newSlice)
	if err != nil {
		panic(err)
	}

	os.WriteFile("resources/db.json", newSliceJson, 0644)

	return "S"
}

func ListHabits() []api.Habit {
	var fileSlice []api.Habit

	jsonFile, err := os.ReadFile("resources/db.json")
	if err != nil {
		panic(err)
	}

	if err := json.Unmarshal(jsonFile, &fileSlice); err != nil {
		panic(err)
	}

	return fileSlice
}
