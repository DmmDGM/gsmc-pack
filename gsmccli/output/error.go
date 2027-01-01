package output

func Error(err string) {
	Line("Error:", 1, 7, "%s\n", err)
}
