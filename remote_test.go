package model

import (
	"context"
	"errors"
	"testing"
)

type fakeRemote struct {
	reply string
	err   error
	asked string
}

func (f *fakeRemote) Status(context.Context) (bool, string) { return true, "ready (remote)" }
func (f *fakeRemote) Chat(_ context.Context, system, user string, _ any) (string, Usage, error) {
	f.asked = system + "|" + user
	return f.reply, Usage{PromptTokens: 7, ReplyTokens: 3}, f.err
}

func TestRemoteTakesTheCalls(t *testing.T) {
	r := &fakeRemote{reply: `{"a":1}`}
	c := New("http://127.0.0.1:1", "cloud-model", 4096) // nothing listens there: a call that reached it would fail
	c.Remote = r
	if ok, s := c.Status(context.Background()); !ok || s != "ready (remote)" {
		t.Errorf("status %v %s", ok, s)
	}
	var calls []Call
	Observer = func(c Call) { calls = append(calls, c) }
	defer func() { Observer = nil }()
	var out struct{ A int }
	u, err := c.ChatJSON(WithLabel(context.Background(), Label{Kind: "review"}), "sys", "user", nil, &out)
	if err != nil || out.A != 1 || u.PromptTokens != 7 || u.Took <= 0 || r.asked != "sys|user" {
		t.Fatalf("out %+v usage %+v err %v asked %q", out, u, err, r.asked)
	}
	if len(calls) != 2 || calls[0].Done || !calls[1].Done || calls[1].Reply != `{"a":1}` || calls[1].Label.Kind != "review" || calls[1].Model != "cloud-model" {
		t.Errorf("observer saw %+v", calls)
	}

	r.reply = "not json"
	if _, err := c.ChatJSON(context.Background(), "s", "u", nil, &out); err == nil {
		t.Error("a reply that is not JSON was taken")
	}
	r.err = errors.New("service said 500")
	calls = nil
	if _, err := c.ChatJSON(context.Background(), "s", "u", nil, &out); err == nil || calls[1].Err != "service said 500" {
		t.Errorf("err %v, observer %+v", err, calls)
	}
}
