package main

import "fmt"

type WeightedObject struct {
	name          string
	weight        float32
	currentWeight float32
}

const rounds = 10

func main() {

	weights := []WeightedObject{
		{name: "Greg", weight: 5},
		{name: "Trevor", weight: 2},
		{name: "Mondy", weight: 3},
	}

	for i := range weights {
		weights[i].currentWeight = weights[i].weight
	}

	totalWeights := getTotalWeightAmount(weights)

	var selectedWeights []string

	for range rounds {
		biggestWeight := getBiggestCurrentWeight(weights)

		biggestWeight.currentWeight = biggestWeight.currentWeight + (biggestWeight.weight - totalWeights)

		for i := range weights {
			if &weights[i] != biggestWeight {
				weights[i].currentWeight += weights[i].weight
			}
		}

		selectedWeights = append(selectedWeights, biggestWeight.name)

	}

	for _, weight := range selectedWeights {
		fmt.Println(weight)
	}

}

func getBiggestCurrentWeight(weights []WeightedObject) *WeightedObject {
	biggestWeightIndex := 0

	for i := range weights {
		if weights[i].currentWeight > weights[biggestWeightIndex].currentWeight {
			biggestWeightIndex = i
		}
	}

	return &weights[biggestWeightIndex]
}

func getTotalWeightAmount(weights []WeightedObject) float32 {
	var total float32

	for _, weight := range weights {
		total += weight.weight
	}

	return total
}
