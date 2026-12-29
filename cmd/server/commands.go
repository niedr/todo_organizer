package main

import (
	"bufio"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"accounts-app/internal/accounts"
	"golang.org/x/term"
)

func healthcheck() error {
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if host == "" || host == "0.0.0.0" {
		host = "127.0.0.1"
	} else if host == "::" {
		host = "::1"
	}
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://" + net.JoinHostPort(host, port) + "/healthz")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("healthcheck: HTTP %d", resp.StatusCode)
	}
	return nil
}

func setup(db *sql.DB) error {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return errors.New("Bitte die Einrichtung in einem interaktiven Terminal starten.")
	}
	fmt.Print("E-Mail: ")
	email, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return err
	}
	fmt.Print("Passwort (mindestens 6 Zeichen): ")
	password, err := term.ReadPassword(fd)
	fmt.Println()
	if err != nil {
		return err
	}
	fmt.Print("Passwort wiederholen: ")
	repeat, err := term.ReadPassword(fd)
	fmt.Println()
	if err != nil {
		return err
	}
	if string(password) != string(repeat) {
		return errors.New("Die Passwörter stimmen nicht überein.")
	}
	if err := accounts.SetupLocalOperator(context.Background(), db, email, string(password)); err != nil {
		return err
	}
	fmt.Println("Betreiberkonto angelegt.")
	return nil
}
