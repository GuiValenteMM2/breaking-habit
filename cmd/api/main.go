package main

import (
	"fmt"

	api "github.com/GuiValenteMM2/breaking-habit/api"
	pers "github.com/GuiValenteMM2/breaking-habit/cmd/internal/persistance"
)

func main() {
	var habit1 api.Habit = api.Habit{1, "Doom Scroll", "up to 1 entire hour scrolling down on youtube", 60, 'N', "01/01/26", "B"}
	fmt.Println(pers.CreateHabit(habit1))
	fmt.Println(pers.ListHabits())
}
