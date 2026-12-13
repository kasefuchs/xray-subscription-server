package userinfo

import "fmt"

const Header = "subscription-userinfo"

type Info struct {
	Upload   uint64
	Download uint64
	Total    uint64
	Expire   int64
}

func (i Info) Line() string {
	return fmt.Sprintf("#%s: %s", Header, i)
}

func (i Info) String() string {
	return fmt.Sprintf(
		"upload=%d; download=%d; total=%d; expire=%d",
		i.Upload,
		i.Download,
		i.Total,
		i.Expire,
	)
}
