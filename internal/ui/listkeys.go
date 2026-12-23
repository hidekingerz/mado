package ui

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

// listMove is a step through one of the panels that are a list: the
// links, the code, the settings, a help taller than its pane.
type listMove int

const (
	moveNone listMove = iota
	moveUp
	moveDown
	moveHalfUp
	moveHalfDown
	movePageUp
	movePageDown
	moveTop
	moveBottom
)

// listMoveOf reads a key as a step through a list. The arrows, the
// page keys, home and end always are one, so a list can be walked
// whatever the movement actions are bound to; after them come the
// keys of those actions, so a panel moves with the keys the tree and
// the file move with (#89).
func (m Model) listMoveOf(msg tea.KeyPressMsg) listMove {
	switch msg.String() {
	case "up", "ctrl+p":
		return moveUp
	case "down", "ctrl+n":
		return moveDown
	case "pgup":
		return movePageUp
	case "pgdown":
		return movePageDown
	case "home":
		return moveTop
	case "end":
		return moveBottom
	}
	k := m.keys
	switch {
	case key.Matches(msg, k.Up):
		return moveUp
	case key.Matches(msg, k.Down):
		return moveDown
	case key.Matches(msg, k.HalfPageUp):
		return moveHalfUp
	case key.Matches(msg, k.HalfPageDown):
		return moveHalfDown
	case key.Matches(msg, k.Top):
		return moveTop
	case key.Matches(msg, k.Bottom):
		return moveBottom
	}
	return moveNone
}

// rows turns the step into a number of rows to move by, in a list of
// n rows of which page are on screen. Negative is up.
func (mv listMove) rows(page, n int) int {
	page = max(page, 1)
	switch mv {
	case moveUp:
		return -1
	case moveDown:
		return 1
	case moveHalfUp:
		return -max(page/2, 1)
	case moveHalfDown:
		return max(page/2, 1)
	case movePageUp:
		return -page
	case movePageDown:
		return page
	case moveTop:
		return -n
	case moveBottom:
		return n
	}
	return 0
}
