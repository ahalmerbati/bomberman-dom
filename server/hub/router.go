package hub

import (
	"encoding/json"

	"bomberman-dom/errs"
)

func (h *Hub) handle(c *client, msg wireMessage) {
	switch msg.Type {
	case MsgJoin:
		var p joinPayload
		if json.Unmarshal(msg.Data, &p) != nil {
			h.send(c, MsgJoinError, JoinErrorMsg{Reason: errs.ReasonNicknameInvalid})
			return
		}
		h.join(c, p.Nickname)

	case MsgChat:
		if !c.chatLimit.allow() {
			if c.chatWarn.allow() {
				h.send(c, MsgChatError, ChatErrorMsg{Reason: errs.ReasonChatRateLimited})
			}
			return
		}
		var p chatPayload
		if json.Unmarshal(msg.Data, &p) != nil {
			return
		}
		h.chat(c, p.Text)

	case MsgInput:
		var p inputPayload
		if json.Unmarshal(msg.Data, &p) != nil {
			return
		}
		h.input(c, p.Action)

	default:
		// Unknown types are ignored on purpose: a bad client must not be
		// able to crash or stall the room.
	}
}