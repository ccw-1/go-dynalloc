package dynalloc

// run executes a parse plan against SVC 99.
func (p *execPlan) run(c *Command) (*Result, error) {
	switch p.kind {
	case planSingle:
		return p.runSingle(c)
	case planAllocConcat:
		return p.runAllocConcat(c)
	case planFreeList:
		return p.runFreeList(c)
	case planFreeAll:
		return p.runFreeAll(c)
	default:
		return nil, ErrUnsupported
	}
}

func (p *execPlan) runSingle(c *Command) (*Result, error) {
	primary := p.primary
	res, err := executeRequest(primary, c.VerbName())
	if err != nil {
		if p.reuse && p.reuseFree != nil {
			if _, freeErr := executeRequest(p.reuseFree, "FREE"); freeErr == nil {
				res, err = executeRequest(primary, c.VerbName())
				if err != nil {
					return res, err
				}
			} else {
				return res, err
			}
		} else {
			return res, err
		}
	}
	if !hasTextUnit(primary, DALPATH) && p.ddName != "" {
		removeInUse(p.ddName)
	}
	return res, nil
}

func hasTextUnit(req *Request, key uint16) bool {
	_, ok := req.Find(key)
	return ok
}

// removeInUse marks a freshly allocated resource not-in-use, matching what
// TSO/E ALLOCATE does after assigning the permanently allocated attribute.
func removeInUse(dd string) {
	req := &Request{Verb: VerbUnalloc}
	req.Add(TUText(DUNDDNAM, dd), TUFlag(DUNREMOV))
	sortRequest(req)
	_, _ = executeRequest(req, "REMOVE")
}

func (p *execPlan) runAllocConcat(c *Command) (*Result, error) {
	var allocated []string
	freeAll := func() {
		for i := len(allocated) - 1; i >= 0; i-- {
			fr := &Request{Verb: VerbUnalloc}
			fr.Add(TUText(DUNDDNAM, allocated[i]), TUFlag(DUNUNALC))
			_, _ = executeRequest(fr, "FREE")
		}
	}
	if p.reuse && p.reuseFree != nil {
		// REUSE with a data set list starts from a clean ddname.
		_, _ = executeRequest(p.reuseFree, "FREE")
	}
	res, err := executeRequest(p.primary, "ALLOCATE")
	if err != nil {
		return res, err
	}
	allocated = append(allocated, p.ddName)
	if !hasTextUnit(p.primary, DALPATH) {
		removeInUse(p.ddName)
	}
	for _, ex := range p.extras {
		r, err := executeRequest(ex, "ALLOCATE")
		if err != nil {
			freeAll()
			return r, err
		}
		if dd, ok := textUnitText(ex, DALDDNAM); ok {
			allocated = append(allocated, dd)
			removeInUse(dd)
		}
	}
	if p.concat != nil {
		cr, err := executeRequest(p.concat, "CONCAT")
		if err != nil {
			freeAll()
			return cr, err
		}
	}
	return res, nil
}

func (p *execPlan) runFreeList(c *Command) (*Result, error) {
	var last *Result
	var subs []*Result
	for _, req := range p.freeList {
		res, err := executeRequest(req, "FREE")
		if res != nil {
			subs = append(subs, res)
			last = res
		}
		if err != nil {
			if last != nil {
				last.Sub = subs
			}
			return last, err
		}
	}
	if last != nil {
		last.Sub = subs
	}
	return last, nil
}

// VerbName returns a short operation label for errors.
func (c *Command) VerbName() string {
	if c != nil && c.Verb == VerbUnalloc {
		return "FREE"
	}
	if c != nil && c.Verb == VerbConcat {
		return "CONCAT"
	}
	return "ALLOCATE"
}

func textUnitText(req *Request, key uint16) (string, bool) {
	tu, ok := req.Find(key)
	if !ok {
		return "", false
	}
	return tu.Text(), true
}

func (p *execPlan) runFreeAll(c *Command) (*Result, error) {
	type entry struct {
		dd  string
		att byte
		typ byte
	}
	var entries []entry
	for rel := uint32(1); rel <= 65535; rel++ {
		req := &Request{Verb: VerbInfoRetrieval}
		req.Add(TUUint16(DINRELNO, uint16(rel)))
		req.Add(TUBytes(DINRTDDN, ebcSpaces(8)))
		req.Add(TUBytes(DINRTDSN, ebcSpaces(44)))
		req.Add(TUBytes(DINRTATT, []byte{0}))
		req.Add(TUBytes(DINRTLST, []byte{0}))
		req.Add(TUBytes(DINRTTYP, []byte{0}))
		sortRequest(req)
		res, err := executeRequest(req, "INFO")
		if err != nil {
			if se, ok := err.(*SVC99Error); ok && se.ErrorCode == 0x0444 {
				break
			}
			return res, err
		}
		if res.DDName != "" {
			entries = append(entries, entry{dd: res.DDName, att: res.Attributes, typ: res.EntryType})
		}
	}
	out := &Result{}
	var firstErr error
	for _, e := range entries {
		if e.att&0x08 == 0 { // not dynamically allocated
			continue
		}
		if e.att&0x40 != 0 { // marked in-use
			continue
		}
		req := &Request{Verb: VerbUnalloc}
		req.Add(TUText(DUNDDNAM, e.dd), TUFlag(DUNUNALC))
		if e.att&0x04 != 0 { // insulated DD
			req.Add(TUFlag(DUNINSDD))
		}
		sortRequest(req)
		r, err := executeRequest(req, "FREE")
		if r != nil {
			out.Sub = append(out.Sub, r)
		}
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return out, firstErr
}
