package doctor

import "context"

// checkRoles checks the settings of the roles (ADR 0051), which bfc reads
// from the default branch's config and from the developer's own file.
func checkRoles(ctx context.Context, e *env) Result {
	if e.s == nil || e.self.Roles == nil {
		return skip("needs a git repository")
	}
	problems, err := e.self.Roles(ctx, e.s)
	switch {
	case err != nil:
		return fail("correct the file; bfc config shows the settings once it is valid", "%v", err)
	case len(problems) > 0:
		r := warn("the settings of the roles name what is not there")
		r.Items = problems
		return r
	}
	return pass("the settings of the roles are valid")
}
