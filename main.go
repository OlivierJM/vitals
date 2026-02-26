package main

import (
	"fmt"
	"log"

	"github.com/olivierjm/vitals/internal/collector"
	sshclient "github.com/olivierjm/vitals/internal/ssh"
)

func main() {
	fmt.Println("Server vitals agent -- starting ...")

	// we create a config
	// I need to find a way to securely load config without exposing server credentials
	config := sshclient.SSHConfig{
		Host:     "localhost",
		Port:     2222,
		User:     "root",
		Password: "root", // default password for this image
	}
	// create a client based on the config above

	client := sshclient.NewSSHClient(config)

	err := client.Connect()

	if err != nil {
		log.Fatalf("Connection to the server failed: %v", err)
	}

	defer client.Close()

	fmt.Println("Connection to the server successful")

	c := collector.NewCollector(client)

	snapshot, err := c.Collect()

	if err != nil {
		log.Fatalf("Collection failed: %v", err)
	}

	fmt.Printf("\n📊 Raw Snapshot:\n")
	fmt.Printf("CPU Load (1/5/15): %.2f / %.2f / %.2f\n",
		snapshot.CPU.LoadAvg1,
		snapshot.CPU.LoadAvg5,
		snapshot.CPU.LoadAvg15,
	)

	// // We can then run our server command from here after a successful connection
	// output, err := client.RunCommand("uptime")
	// if err != nil {
	// 	log.Fatalf("Failed to run command: %v", err)
	// }

	// fmt.Println("Server uptime", output)

	fmt.Println("Command executed successfully")

}
