package naming

const (
	uppercasePDFExtension = ".PDF"
	lowercasePDFExtension = ".pdf"
)

func extensionsCompatible(sourceExtension, targetExtension string) bool {
	return normalizeSourceExtension(sourceExtension) == targetExtension
}

func normalizeSourceExtension(extension string) string {
	if extension == uppercasePDFExtension {
		return lowercasePDFExtension
	}
	return extension
}
