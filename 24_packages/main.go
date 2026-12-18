package main

// go mod tidy
import (
	"myapp/auth"
	"myapp/user"

	"github.com/fatih/color"
)

func main() {
	underlined := color.New(color.FgRed)

	auth.Loginwithcredentials("aurpit", "abc")
	session := auth.Getsession()
	underlined.Println(session)

	profile := user.User{
		Email: "user@gmail.com",
		Name:  "joe",
	}
	underlined.Println(profile.Email)
}