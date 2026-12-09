package main

import "testing"

func TestSolve(t *testing.T) {
	answer_a, answer_b, answer_c, answer_d, answer_e := 16, 11, 30, 35, 3341

	solve_a := solve("obbvb")
	solve_b	:= solve("roygbv")
	solve_c := solve("vbgyor")
	solve_d := solve("vvvvvv")
	solve_e := solve("vvbbyobvroovbrvbyvrbbovobrybvbrvoyorrvbrvroybyoyyvyvrooyoyrobrrrboyvorybybyvbobyoyyvboybbrrobvboyorrovyyobrybovbovrvbvbvvbboyrbvyrbvvoybybvbrobyvvrvovooyyboovybbvyrbovrvyvvbvvvvbrboborvrbbvvbybovoryoboobyvvyvbvryyoooorbovbovorbrbrybrovbrbbyvrbbvbbyvboororrbobbyororryrovbobbovobyroybryvvybbbrybvobyvoyyrrbrvbroovryoybroybvybbbbryvoborbvbboovboovrrvvbbyorbboyvroorobyobyovyrboboyvbvyrvroyyvyvvovrvvvbbvbbbbvbobvvrbroyooryobvoyvyovroyybvyyyoovvborbobyrorrbrryvyyyvovvvyvbbyrrvoybobyrobobbobvyovvryvvbbobrrbrbyybooorbboybbrryvvrbbbovyyvvbboobbrvrvobvyvvvrvbrrvvyobyvvrbboyoobobyvyybvoyoobrbvbrrvrbrvbyyyyvrrbyovovvbobyoobvoyrryrryorvrvvbboboyyvobrvybvovovbryyyoobrvrybbryrrbrorvvrvoorbboyooyrvboyooooyoyrorboybbbbbbyvvrrrovbyybvryoryovvvrbbbbrbrryooryryobvbvvvybbbbrrrrbbooobrbyobybbboyoryrvobryboyvbryorrbryoyrrvoyyvbvoyvbvyoyvrbooorvbryoooorvrobobbbrybyvyovvoyyyvoboybyorrooyyvvvobyoybovvborrvyvvbbyvybryooobyvyobbyrbv")

	if solve_a != answer_a {
		t.Fatalf("Got %d, expected %d", solve_a, answer_a)
	}

	if solve_b != answer_b {
		t.Fatalf("Got %d, expected %d", solve_b, answer_b)
	}

	if solve_c != answer_c {
		t.Fatalf("Got %d, expected %d", solve_c, answer_c)
	}

	if solve_d != answer_d {
		t.Fatalf("Got %d, expected %d", solve_d, answer_d)
	}

	if solve_e != answer_e {
		t.Fatalf("Got %d, expected %d", solve_e, answer_e)
	}
}

func TestRearrange(t *testing.T) {
	max_a, max_b, max_c, max_d := "rrbbyy", "rvvvbg", "rvgyyyoooo", "rrrvvvbbbgggyyyooo"
	total_a, total_b, total_c, total_d := 32, 33, 55, 103

	program_a := getMaxProgram("rybryb")
	program_b := getMaxProgram("vrvbvg")
	program_c := getMaxProgram("groovyyoyo")
	program_d := getMaxProgram("roygbvroygbvroygbv")

	solve_a := solve(max_a)
	solve_b := solve(max_b)
	solve_c := solve(max_c)
	solve_d := solve(max_d)

	// rybryb
	if program_a != max_a {
		t.Fatalf("Failed max to get max program %v, expected %v", program_a, max_a)
	}
	if solve_a != total_a {
		t.Fatalf("Got max %d, expected %d", solve_a, total_a)
	}

	// vrvbvg
	if program_b != max_b {
		t.Fatalf("Failed max to get max program %v, expected %v", program_b, max_b)
	}
	if solve_b != total_b {
		t.Fatalf("Got max %d, expected %d", solve_b, total_b)
	}

	// groovyyoyo
	if program_c != max_c {
		t.Fatalf("Failed max to get max program %v, expected %v", program_c, max_c)
	}
	if solve_c != total_c {
		t.Fatalf("Got max %d, expected %d", solve_c, total_c)
	}

	// roygbvroygbvroygbv
	if program_d != max_c {
		t.Fatalf("Failed max to get max program %v, expected %v", program_d, max_d)
	}
	if solve_d != total_d {
		t.Fatalf("Got max %d, expected %d", solve_d, total_d)
	}

}
