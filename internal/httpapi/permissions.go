package httpapi

import (
	"bytes"
	"encoding/binary"
	"os"

	"golang.org/x/sys/unix"
)

func grantPGAdmin(dir string) bool {
	return grantDataUID(dir, 5050)
}

func grantDataUID(dir string, uid uint32) bool {
	fd, e := unix.Open(dir, unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if e != nil {
		return false
	}
	defer unix.Close(fd)
	var st unix.Stat_t
	if unix.Fstat(fd, &st) != nil || st.Uid != uint32(os.Geteuid()) {
		return false
	}
	if st.Uid == uid {
		return st.Mode&077 == 0
	}
	acl := binary.LittleEndian.AppendUint32(nil, 2)
	for _, row := range [][3]uint32{{1, 7, 0xffffffff}, {2, 7, uid}, {4, 0, 0xffffffff}, {16, 7, 0xffffffff}, {32, 0, 0xffffffff}} {
		acl = binary.LittleEndian.AppendUint16(acl, uint16(row[0]))
		acl = binary.LittleEndian.AppendUint16(acl, uint16(row[1]))
		acl = binary.LittleEndian.AppendUint32(acl, row[2])
	}
	buf := make([]byte, len(acl))
	n, err := unix.Fgetxattr(fd, "system.posix_acl_access", buf)
	if err == nil {
		return n == len(acl) && bytes.Equal(buf, acl)
	}
	if err != unix.ENODATA || st.Mode&077 != 0 {
		return false
	}
	return unix.Fsetxattr(fd, "system.posix_acl_access", acl, 0) == nil
}
