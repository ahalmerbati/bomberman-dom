package errs

import "errors"

const (
	ReasonNicknameTaken   = "nickname_taken"
	ReasonNicknameInvalid = "nickname_invalid"
	ReasonRoomFull        = "room_full"
	ReasonGameInProgress  = "game_in_progress"
	ReasonAlreadyJoined   = "already_joined"

	ReasonChatEmpty       = "chat_empty"
	ReasonChatTooLong     = "chat_too_long"
	ReasonChatRateLimited = "chat_rate_limited"
	ReasonNotJoined       = "not_joined"
)

type Error struct {
	Reason string
	msg    string
}

func (e *Error) Error() string { return e.msg }

// Sentinel errors
var (
	NicknameTaken   = &Error{ReasonNicknameTaken, "nickname is already taken"}
	NicknameInvalid = &Error{ReasonNicknameInvalid, "nickname is empty, too long, or has invalid characters"}
	RoomFull        = &Error{ReasonRoomFull, "room already has 4 players"}
	GameInProgress  = &Error{ReasonGameInProgress, "a game is already running"}
	AlreadyJoined   = &Error{ReasonAlreadyJoined, "this connection has already joined"}

	ChatEmpty       = &Error{ReasonChatEmpty, "chat message is empty"}
	ChatTooLong     = &Error{ReasonChatTooLong, "chat message is longer than 300 characters"}
	ChatRateLimited = &Error{ReasonChatRateLimited, "sending chat messages too fast"}
	NotJoined       = &Error{ReasonNotJoined, "join the lobby before chatting"}
)

func Reason(err error) string {
	var e *Error
	if errors.As(err, &e) {
		return e.Reason
	}
	return ""
}