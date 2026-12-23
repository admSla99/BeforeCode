package doctor

import "context"

// Roles is what bfc knows of the settings of the roles (ADR 0051).
type Roles struct {
	// Skills has a line for each role that gets some.
	Skills []string
	// Problems are what the settings name that is not there, and skills that
	// no session gets.
	Problems []string
}

// checkRoles checks the settings of the roles, which bfc reads from the
// default branch's config and from the developer's own file.
func checkRoles(ctx context.Context, e *env) Result {
	if e.s == nil || e.self.Roles == nil {
		return skip("needs a git repository")
	}
	roles, err := e.self.Roles(ctx, e.s)
	if err != nil {
		return fail("correct the file; bfc config shows the settings once it is valid", "%v", err)
	}
	r := pass("the settings of the roles are valid")
	if len(roles.Skills) > 0 {
		r.Detail += "; their skills:"
	}
	if len(roles.Problems) > 0 {
		r = warn("the settings of the roles or the skills have a problem; no session stops for it")
	}
	r.Items = append(roles.Problems, roles.Skills...)
	return r
}
