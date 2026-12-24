package packages

import "fmt"

// maxUpdates is how many lists get their own command.
const maxUpdates = 3

// Fix says how to get rid of the problems of a package.
type Fix struct {
	Todo    string   // one or two lines
	Updates []string // for each list that has the package. Most are commands.
	Else    string   // what to do about the rest, or an empty string
}

// Fix tells what is known, and no more: some problems have no fixed version, and of others
// only the last bad version is known.
func (r Result) Fix() Fix {
	const bigStep = "That is a big step, so read first what changed."
	to := r.UpdateTo
	var f Fix
	switch {
	case len(r.Problems) > 0 && r.Problems[0].Malicious: // the worst problem is the first
		f.Todo = "Somebody made this version to attack people. Remove it now.\n" +
			"Then replace every password and key on the computers that installed it."
		return f
	case r.Above != "":
		to = r.Above
		f.Todo = "Versions up to " + r.Above + " have a problem. If there is a newer one, update to it."
		f.Else = "If there is none, look at the links, or use another package."
		if BigStep(r.Version, to) {
			f.Todo += "\n" + bigStep
			return f
		}
	case r.UpdateTo == "":
		f.Todo = "No fixed version is known. Look at the links, or use another package."
		return f
	default:
		if r.NoFix > 0 {
			f.Else = fmt.Sprintf("For %d of the problems, no fixed version is known. Look at the links.", r.NoFix)
		}
		if BigStep(r.Version, to) {
			f.Todo = "Update to " + to + " or newer. " + bigStep
			return f
		}
		f.Todo = "Update to " + to + " or newer:"
	}
	for i, file := range r.Files {
		if i == maxUpdates {
			f.Updates = append(f.Updates, "and the same for the other lists that have it")
			break
		}
		f.Updates = append(f.Updates, r.Update(file))
	}
	return f
}
