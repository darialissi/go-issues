package solid

import (
	"fmt"
	"io"
	"strings"

	"github.com/darialissi/go-issues/utils"
)

type Sender interface {
	Send(w io.Writer, payload string) error
}

type PushSender struct{}
type EmailSender struct{}
type SmsSender struct{}

func (*PushSender) Send(w io.Writer, payload string) error {
	msg := fmt.Sprintf("sent via push: %s", payload)
	fmt.Fprintln(w, msg)
	return nil
}

func (*EmailSender) Send(w io.Writer, payload string) error {
	msg := fmt.Sprintf("sent via email: %s", payload)
	fmt.Fprintln(w, msg)
	return nil
}

func (*SmsSender) Send(w io.Writer, payload string) error {
	if len(payload) > 70 {
		msg := fmt.Sprintf("sms too long: %d", len(payload))
		fmt.Fprintln(w, msg)
	} else {
		msg := fmt.Sprintf("sent via sms: %s", payload)
		fmt.Fprintln(w, msg)
	}
	return nil
}

var routeFactories = map[string]Sender{
	"push":  &PushSender{},
	"email": &EmailSender{},
	"sms":   &SmsSender{},
}

func routeNotifications(r io.Reader, w io.Writer) error {
	for line := range utils.ReadLinesChan(r) {

		route, payload, _ := strings.Cut(line, ":")

		factory, ok := routeFactories[route]
		if !ok {
			continue
		}

		factory.Send(w, payload)
	}
	return nil
}
