package main

func main() {

	/*
		i := 5

		switch i {
		case 1:
			fmt.Println("one")
		case 2:
			fmt.Println("two")
		case 3:
			fmt.Println("three")
		default:
			fmt.Println("other")
		}
	*/

	// mutiple condition switch

	/*
		switch time.Now().Weekday() {
			case time.Saturday, time.Sunday:{
				fmt.Println("it's weekend")
			}
			default:
			{
				fmt.Println("it's workday")
			}
		}
	*/

	//type switch

	/*
		whoAmI := func(i interface{}) {
			switch t := i.(type) {
			case int:
				fmt.Println("its's interger")
			case string:
				fmt.Println("its's string")
			case bool:
				fmt.Println("its's boolean")
			default:
				fmt.Println("other", t)
			}
		}

		whoAmI(10.0)
	*/
}
