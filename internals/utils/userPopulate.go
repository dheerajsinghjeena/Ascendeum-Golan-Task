package utils

import (
	"fmt"
	"go-lang-task/internals/controllers"
	"go-lang-task/internals/models"
	"go-lang-task/internals/service"
	"math/rand"
	"sync"
	"time"
)

func GenerateUsers(n int, maxConcurrent int) {
	sem := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup

	for i := 1; i <= n; i++ {
		wg.Add(1)

		go func(userId int) {
			defer wg.Done()
			sem <- struct{}{}        // acquire slot
			defer func() { <-sem }() // release slot

			// Random delay
			delay := time.Duration(rand.Intn(991)+10) * time.Millisecond
			time.Sleep(delay)

			answerFlag := rand.Intn(2) == 1
			user := models.UserRequestStruct{
				UserId:     userId,
				AnswerFlag: answerFlag,
			}

			service.SendToSubmitEndpoint(user)
		}(i)
	}

	wg.Wait() // wait for all goroutines to finish

	fmt.Printf("Metrics -> Correct: %d, Incorrect: %d\n", controllers.Engine.Correct, controllers.Engine.Incorrect)
}
