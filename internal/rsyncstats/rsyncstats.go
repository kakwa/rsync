package rsyncstats

type TransferStats struct {
	Read             int64 // total bytes read (from network connection)
	Written          int64 // total bytes written (to network connection)
	Size             int64 // total size of files
	FilesCreated     int64 // number of files created
	FilesDeleted     int64 // number of files deleted
	FilesModified    int64 // number of files modified
	MetadataModified int64 // number of files with metadata (owner/permissions) modified
}
