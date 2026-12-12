package seed

type CSVWorkbookEntry struct {
	SeedKey   string
	GCSObject string
}

type CSVManifest struct {
	Workbooks []CSVWorkbookEntry
}

func DefaultCSVManifest() CSVManifest {
	return CSVManifest{}
}
