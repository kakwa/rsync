package sender

import (
	"github.com/gokrazy/rsync/internal/rsyncwire"
)

// rsync/exclude.c:send_filter_list
//
// When the receiver is going to delete files (--delete*) or prune empty
// directories (--prune-empty-dirs), it needs the sender’s filter rules to
// know which files the sender excluded, so that it does not delete them.
// The receiver only reads the list in that case (see exclude.c:
// recv_filter_list), so the sender must only send it in that case, too.
func (st *Transfer) SendFilterList(c *rsyncwire.Conn) error {
	if !st.Opts.DeleteMode() && !st.Opts.PruneEmptyDirs() {
		return nil
	}
	for _, rule := range st.Opts.FilterRules() {
		if err := c.WriteInt32(int32(len(rule))); err != nil {
			return err
		}
		if err := c.WriteString(rule); err != nil {
			return err
		}
	}
	return c.WriteInt32(0)
}
