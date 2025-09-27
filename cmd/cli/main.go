package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("🏘️  Welcome to Coding Village Builder!")
	fmt.Println("=====================================")

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("\n> Enter command (help, login, village, challenge, quit): ")
		scanner.Scan()
		command := strings.TrimSpace(strings.ToLower(scanner.Text()))

		switch command {
		case "help":
			showHelp()
		case "login":
			handleLogin()
		case "village":
			showVillage()
		case "challenge":
			showChallenges()
		case "quit", "exit":
			fmt.Println("Thanks for playing! 👋")
			return
		default:
			fmt.Println("Unknown command. Type 'help' for available commands.")
		}
	}
}

func showHelp() {
	fmt.Println("\nAvailable Commands:")
	fmt.Println("- help: Show this help message")
	fmt.Println("- login: Login or register")
	fmt.Println("- village: View your village")
	fmt.Println("- challenge: View coding challenges")
	fmt.Println("- quit: Exit the game")
}

func handleLogin() {
	fmt.Println("\n🔐 Login System")
	fmt.Println("(Implementation coming soon)")
}

func showVillage() {
	fmt.Println("\n🏘️  Your Village")
	fmt.Println("(Implementation coming soon)")
}

func showChallenges() {
	fmt.Println("\n💻 Coding Challenges")
	fmt.Println("(Implementation coming soon)")
}