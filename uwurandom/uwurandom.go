package uwurandom

import (
	"math/rand"
)

type UwuOutput struct {
	// Output is what it appends the silly strings to
	Output []string
}

func Generate(num int) (*UwuOutput, error) {
	actions := []string{
		"*tilts head*",
		"*twitches ears slightly*",
		"*purrs*",
		"*falls asleep*",
		"*sits on ur keyboard*",
		"*nuzzles*",
		"*stares at u*",
		"*points towards case of monster zero ultra*",
		"*sneezes*",
		"*plays with yarn*",
		"*eats all ur doritos*",
		"*lies down on a random surface*",
	}
	nonsense := []string{
		"aa", "am", "an", "ao", "eo", "ew", "me", "mr", "ny", "ow", "pp", "pu", "ra", "re",
		"rm", "rn", "ro", "rp", "rw", "ur", "wm", "wn", "wp", "wr", "ww", "ya",
	}

	// randomly generate a number from 0 to 10
	number := rand.Intn(10)
	values := &UwuOutput{
		Output: []string{},
	}

	switch number {
	case 0:
		values.Output = append(values.Output, "uwu")
	case 1:
		random_2 := rand.Intn(22) + 5
		for range random_2 {
			randIndex := rand.Intn(len(nonsense))
			values.Output = append(values.Output, nonsense[randIndex])
		}
	case 2:
		random_2 := rand.Intn(4) + 3
		values.Output = append(values.Output, "ny")
		for range random_2 {
			values.Output = append(values.Output, "a")
		}
		values.Output = append(values.Output, "~")
	case 3:
		random_2 := rand.Intn(3) + 3
		values.Output = append(values.Output, ">")
		for range random_2 {
			values.Output = append(values.Output, "/")
		}
		values.Output = append(values.Output, "<")
	case 4:
		values.Output = append(values.Output, ":3")
	case 5:
		randIndex := rand.Intn(len(actions))
		values.Output = append(values.Output, actions[randIndex])
	case 6:
		random_2 := rand.Intn(21) + 5
		for range random_2 {
			random_3 := rune(rand.Intn(26) + 97) // char from 97 to 122 (a-z)
			values.Output = append(values.Output, string(random_3))
		}
	case 7:
		random_2 := rand.Intn(3) + 3
		for range random_2 {
			values.Output = append(values.Output, "A")
		}
	case 8:
		values.Output = append(values.Output, "aw")
		random_2 := rand.Intn(21) + 5
		for range random_2 {
			random_3 := rune(rand.Intn(26) + 97) // char from 97 to 122 (a-z)
			values.Output = append(values.Output, string(random_3))
		}
	case 9:
		values.Output = append(values.Output, "owo")
	}
	return values, nil
}
