package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

type account struct {
	Host string `toml:"host"`
	Port int    `toml:"port"`
	User string `toml:"user"`
	Pass string `toml:"pass"`
}

type config struct {
	Accounts map[string]account `toml:"accounts"`
}

type message struct {
	FromName  string `json:"from_name"`
	FromEmail string `json:"from_email"`
	Date      string `json:"date"`
	Subject   string `json:"subject"`
}

type result struct {
	Status   string    `json:"status"`
	Account  string    `json:"account"`
	Messages []message `json:"messages"`
	Error    string    `json:"error,omitempty"`
}

func prompt(r *bufio.Reader, label string) string {
	fmt.Fprintf(os.Stderr, "%s: ", label)
	s, _ := r.ReadString('\n')
	return strings.TrimSpace(s)
}

func setupConfig(cfgPath string) error {
	fmt.Fprintln(os.Stderr, "No config found. Let's set up your first account.")
	fmt.Fprintln(os.Stderr)

	r := bufio.NewReader(os.Stdin)
	name := prompt(r, "Account name (e.g. personal)")
	host := prompt(r, "IMAP host (e.g. imap.gmail.com)")
	portStr := prompt(r, "Port [993]")
	user := prompt(r, "Username / email")
	pass := prompt(r, "App password")

	if portStr == "" {
		portStr = "993"
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 {
		return fmt.Errorf("invalid port: %q", portStr)
	}
	if name == "" || host == "" || user == "" || pass == "" {
		return fmt.Errorf("all fields are required")
	}

	content := fmt.Sprintf("[accounts.%s]\nhost = %q\nport = %d\nuser = %q\npass = %q\n", name, host, port, user, pass)
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0700); err != nil {
		return err
	}
	if err := os.WriteFile(cfgPath, []byte(content), 0600); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "\nConfig written to %s\n\n", cfgPath)
	return nil
}

func fatal(accountName, msg string) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(result{Status: "error", Account: accountName, Messages: []message{}, Error: msg})
	os.Exit(1)
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "usage: %s <account-name>\n", os.Args[0])
		os.Exit(1)
	}
	accountName := os.Args[1]

	home, err := os.UserHomeDir()
	if err != nil {
		fatal(accountName, err.Error())
	}
	cfgPath := filepath.Join(home, ".config", "getimapunread", "config.toml")

	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		if err := setupConfig(cfgPath); err != nil {
			fmt.Fprintln(os.Stderr, "setup failed:", err)
			os.Exit(1)
		}
	}

	var cfg config
	if _, err := toml.DecodeFile(cfgPath, &cfg); err != nil {
		fatal(accountName, "config: "+err.Error())
	}

	acc, ok := cfg.Accounts[accountName]
	if !ok {
		fatal(accountName, fmt.Sprintf("account %q not found in config", accountName))
	}
	if acc.Port == 0 {
		acc.Port = 993
	}

	addr := fmt.Sprintf("%s:%d", acc.Host, acc.Port)
	c, err := imapclient.DialTLS(addr, nil)
	if err != nil {
		fatal(accountName, "dial: "+err.Error())
	}
	defer c.Logout()

	if err := c.Login(acc.User, acc.Pass).Wait(); err != nil {
		fatal(accountName, "login: "+err.Error())
	}

	if _, err := c.Select("INBOX", &imap.SelectOptions{ReadOnly: true}).Wait(); err != nil {
		fatal(accountName, "select: "+err.Error())
	}

	searchData, err := c.Search(&imap.SearchCriteria{
		NotFlag: []imap.Flag{imap.FlagSeen},
	}, nil).Wait()
	if err != nil {
		fatal(accountName, "search: "+err.Error())
	}

	nums := searchData.AllSeqNums()
	if len(nums) > 50 {
		nums = nums[:50]
	}

	out := make([]message, 0, len(nums))
	if len(nums) > 0 {
		seqSet := imap.SeqSetNum(nums...)
		msgs, err := c.Fetch(seqSet, &imap.FetchOptions{Envelope: true}).Collect()
		if err != nil {
			fatal(accountName, "fetch: "+err.Error())
		}
		for _, msg := range msgs {
			if msg.Envelope == nil {
				continue
			}
			m := message{
				Subject: msg.Envelope.Subject,
				Date:    msg.Envelope.Date.UTC().Format("2006-01-02T15:04:05Z"),
			}
			if len(msg.Envelope.From) > 0 {
				m.FromName = msg.Envelope.From[0].Name
				m.FromEmail = msg.Envelope.From[0].Addr()
			}
			out = append(out, m)
		}
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(result{Status: "ok", Account: accountName, Messages: out})
}
