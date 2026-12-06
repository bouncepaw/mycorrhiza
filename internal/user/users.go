package usersvc

import (
	"sort"
	"sync"

	"github.com/bouncepaw/mycorrhiza/internal/user/domain"
)

var users sync.Map
var tokens sync.Map

// YieldUsers creates a channel which iterates existing users.
func YieldUsers() chan *User {
	ch := make(chan *User)
	go func(ch chan *User) {
		users.Range(func(_, v any) bool {
			ch <- v.(*User)
			return true
		})
		close(ch)
	}(ch)
	return ch
}

// ListUsersWithGroup returns a slice with users of desired group.
func ListUsersWithGroup(group userdomain.GroupKind) []string {
	var filtered []string
	for u := range YieldUsers() {
		if u.Group == group {
			filtered = append(filtered, u.Name)
		}
	}
	return filtered
}

// Count returns total users count
func Count() (i uint64) {
	users.Range(func(k, v any) bool {
		i++
		return true
	})
	return i
}

func HasAnyAdmins() bool {
	for u := range YieldUsers() {
		if u.Group == userdomain.GroupAdmin {
			return true
		}
	}
	return false
}

// HasUsername checks whether the desired user exists
func HasUsername(username string) bool {
	_, has := users.Load(username)
	return has
}

// CredentialsOK checks whether a correct user-password pair is provided
func CredentialsOK(username, password string) bool {
	return ByName(username).isCorrectPassword(password)
}

// ByToken finds a user by provided session token
func ByToken(token string) *User {
	// TODO: Needs more session data -- chekoopa
	if usernameUntyped, ok := tokens.Load(token); ok {
		username := usernameUntyped.(string)
		return ByName(username)
	}
	return EmptyUser()
}

// ByName finds a user by one's username
func ByName(username string) *User {
	if userUntyped, ok := users.Load(username); ok {
		user := userUntyped.(*User)
		return user
	}
	return EmptyUser()
}

// DeleteUser removes a user by one's name and saves user database.
func DeleteUser(name string) error {
	user, loaded := users.LoadAndDelete(name)
	if loaded {
		u := user.(*User)
		u.Name = "anon"
		u.Group = userdomain.GroupAnon
		u.Password = ""
		TerminateSessionsOf(name, "")
		return SaveUserDatabase()
	}
	return nil
}

func commenceSession(username, token string) {
	tokens.Store(token, username)
	dumpTokens()
}

func terminateSession(token string) {
	tokens.Delete(token)
	dumpTokens()
}

// TerminateSessionsOf logs the user with the given username out of all their sessions,
// except the one identified by keepToken. Pass an empty keepToken to terminate all of them.
func TerminateSessionsOf(username, keepToken string) {
	terminated := false
	tokens.Range(func(k, v any) bool {
		token := k.(string)
		if v.(string) == username && (keepToken == "" || token != keepToken) {
			tokens.Delete(token)
			terminated = true
		}
		return true
	})
	if terminated {
		dumpTokens()
	}
}

func UsersInGroups() (admins []string, moderators []string, editors []string, readers []string) {
	for u := range YieldUsers() {
		switch u.Group {
		// What if we place the users into sorted slices?
		case userdomain.GroupAdmin:
			admins = append(admins, u.Name)
		case userdomain.GroupModerator:
			moderators = append(moderators, u.Name)
		case userdomain.GroupEditor:
			editors = append(editors, u.Name)
		case userdomain.GroupReader:
			readers = append(readers, u.Name)
		}
	}
	sort.Strings(admins)
	sort.Strings(moderators)
	sort.Strings(editors)
	sort.Strings(readers)
	return
}
