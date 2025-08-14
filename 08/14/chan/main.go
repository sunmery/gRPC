package main

import "sync"

func main() {
	var wg sync.WaitGroup

	wg.Go(func1)
	wg.Go(func2)

	wg.Wait()
}

func func1() {
	println(1)
}

func func2() {
	println(2)
}
