package perm

import "os"

const (
	// OwnerRWXGroupRXOtherRX is rwxr-xr-x (0755). The owner can list, create,
	// and delete entries; group and others can list and enter the directory.
	OwnerRWXGroupRXOtherRX os.FileMode = 0o755

	// OwnerRWGroupROtherR is rw-r--r-- (0644). The owner can read and write
	// the file; group and others can read it.
	OwnerRWGroupROtherR os.FileMode = 0o644
)
