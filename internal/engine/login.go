package engine

// WantsLogin tells whether a problem may go away for someone the site knows.
func (r Reason) WantsLogin() bool { return r == Robot || r == AgeLimit || r == Private }

// With returns an engine that may show sites the login the user already has in
// a browser. It only does so when a site refuses to go on without one: most
// links work without an account, and are better kept apart from it.
func (e *Engine) With(browser string) *Engine {
	c := *e
	c.browser = browser
	return &c
}

// signIn returns an engine that shows the login, or nil when there is none or
// it would not help.
func (e *Engine) signIn(why Reason) *Engine {
	if e.browser == "" || e.signedIn || !why.WantsLogin() {
		return nil
	}
	c := *e
	c.signedIn = true
	return &c
}

// diagnose reads what yt-dlp wrote on stderr. A site that still wants a login
// after it was shown one did not recognize it.
func (e *Engine) diagnose(stderr string) *Problem {
	p := diagnose(stderr)
	if e.signedIn && (p.Reason == Robot || p.Reason == AgeLimit) {
		p.Reason = NoLogin
	}
	return p
}
