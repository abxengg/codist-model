package model

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// chatRemote is ChatJSON for a Remote model: the Observer sees the call start and end, and the reply is decoded
// here, as for a model server the person runs.
func (c *Client) chatRemote(ctx context.Context, system, user string, schema any, out any) (Usage, error) {
	start := time.Now()
	call := Call{ID: nextID(), Label: LabelOf(ctx), Model: c.Name, System: system, User: user, Start: start, Phase: "reading"}
	if Observer != nil {
		Observer(call)
	}
	reply, u, err := c.Remote.Chat(ctx, system, user, schema)
	if u.Took == 0 {
		u.Took = time.Since(start)
	}
	if err == nil {
		if jerr := json.Unmarshal([]byte(reply), out); jerr != nil {
			logger().Warn("model reply not JSON", "model", c.Name, "reply", fmt.Sprintf("%.300s", reply))
			err = fmt.Errorf("the model did not return valid JSON: %.200s", reply)
		}
	}
	if Observer != nil {
		call.Done, call.Reply, call.Usage, call.Phase = true, reply, u, "writing"
		if err != nil {
			call.Err = err.Error()
		}
		Observer(call)
	}
	return u, err
}
