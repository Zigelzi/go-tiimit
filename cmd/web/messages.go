package main

import "github.com/Zigelzi/go-tiimit/cmd/web/view"

// The messages of the red banner at the top of the page, one per failure the
// organizer can tell apart. Several places in a handler share one message
// when the organizer would do the same thing next. How they are written:
// spec/feedback-messages.md.
//
// "Reload the page and try again." is for a failure only a broken address can
// cause; "Try again in a moment." for one that is likely to pass by itself.

// Home: setting up a practice from the attendance report.
var (
	msgFileNotReceived = view.ErrorMessage{
		Title:       "Upload didn't finish",
		Description: "No practice was set up, so upload the file again.",
		CanClose:    true,
	}
	// Refused before it reaches Tiumo, by nginx's size limit (static/upload.js).
	msgUploadTooBig = view.ErrorMessage{
		Title:       "File is too big",
		Description: "Check that it's the attendance report from MyClub.",
		CanClose:    true,
	}
	// About the file's contents; may move to the "No practice was set up" page (I40).
	msgFileNotRead = view.ErrorMessage{
		Title:       "File may be damaged",
		Description: "Its contents couldn't be read, so export the report from MyClub again.",
		CanClose:    true,
	}
	msgPracticeNotSetUp = view.ErrorMessage{
		Title:       "No practice was set up",
		Description: "Upload the file again in a moment.",
		CanClose:    true,
	}
	// Red, not amber, although the practice exists: the organizer has to act
	// before going on (07/Q5).
	msgPracticeNotShown = view.ErrorMessage{
		Title:       "Practice set up, but not shown",
		Description: "Open it from Home.",
		CanClose:    true,
	}
)

// uploadErrors go with every page that has the upload form.
var uploadErrors = view.UploadErrors{TooBig: msgUploadTooBig, NotSent: msgFileNotReceived}

// Practice: moving players, vests and the team tabs.
var (
	msgPlayerNotMovedAddress = view.ErrorMessage{
		Title:       "Player wasn't moved",
		Description: "Reload the page and try again.",
		CanClose:    true,
	}
	msgPlayerNotMoved = view.ErrorMessage{
		Title:       "Player wasn't moved",
		Description: "Try again in a moment.",
		CanClose:    true,
	}
	msgVestNotSavedAddress = view.ErrorMessage{
		Title:       "Vest tap wasn't saved",
		Description: "Reload the page and try again.",
		CanClose:    true,
	}
	msgVestNotSaved = view.ErrorMessage{
		Title:       "Vest tap wasn't saved",
		Description: "Try again in a moment.",
		CanClose:    true,
	}
	// The tab shows no team, so the page is no use until it works (07/R5).
	msgTeamNotShownAddress = view.ErrorMessage{
		Title:       "Team couldn't be shown",
		Description: "Reload the page and try again.",
		CanClose:    false,
	}
	msgTeamNotShown = view.ErrorMessage{
		Title:       "Team couldn't be shown",
		Description: "Try again in a moment.",
		CanClose:    false,
	}
)

// Players: editing a player and setting them active or inactive.
var (
	msgPlayerNotOpenedAddress = view.ErrorMessage{
		Title:       "Player couldn't be opened",
		Description: "Reload the page and try again.",
		CanClose:    true,
	}
	msgPlayerNotOpened = view.ErrorMessage{
		Title:       "Player couldn't be opened",
		Description: "Try again in a moment.",
		CanClose:    true,
	}
	msgPlayerNotShownAddress = view.ErrorMessage{
		Title:       "Player couldn't be shown",
		Description: "Reload the page and try again.",
		CanClose:    true,
	}
	msgPlayerNotShown = view.ErrorMessage{
		Title:       "Player couldn't be shown",
		Description: "Try again in a moment.",
		CanClose:    true,
	}
	// Before Tiumo knows whether the player was being set active or inactive.
	msgPlayerStatusNotChangedAddress = view.ErrorMessage{
		Title:       "Player wasn't changed",
		Description: "Reload the page and try again.",
		CanClose:    true,
	}
	msgPlayerStatusNotChanged = view.ErrorMessage{
		Title:       "Player wasn't changed",
		Description: "Try again in a moment.",
		CanClose:    true,
	}
	msgPlayerNotSetInactive = view.ErrorMessage{
		Title:       "Player wasn't set inactive",
		Description: "Try again in a moment.",
		CanClose:    true,
	}
	msgPlayerNotSetActive = view.ErrorMessage{
		Title:       "Player wasn't set active",
		Description: "Try again in a moment.",
		CanClose:    true,
	}
)

// Settings: invitations.
var (
	msgInvitationNotCreated = view.ErrorMessage{
		Title:       "Invitation wasn't created",
		Description: "Try again in a moment.",
		CanClose:    true,
	}
)
