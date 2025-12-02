package main

import "tcpserver/internal/controller"

func main() {

	controller.Start()

	select {}
}
