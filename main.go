package main

import "encoding/json"

type person struct {
	First string
}

func main() {
	p1 : = person{
		First: "Jenny",
	}

	p2 := person{
		First: "James",
	}

	xp := []person{p1,p2}

	bs, err := json.Marshall(xp)
	if err != nil {
		log.Panic(err)
	}
	fmt.Println("PRINT JSON", string(bs)))

	xp2 := []person{}

	err = json.Unmarshall(bs, &xp2)
	if err != nil {
		log.Panic(err)
	}

	fmt.Println("back into a Go datastructure", xp2)

	http.HandleFunc("/encode", foo)
	http.HandleFunc("/decode", foo)
	http.ListenAndServe(":8080", nil)
	
}

func foo(w http.ResponseWriter, r *http.Request) {

}

func bar(w http.ResponseWritter, r *http.Request) {

}