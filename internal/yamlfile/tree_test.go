package yamlfile

import (
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestParseDocumentRejectsANonMappingFile(t *testing.T) {
	_, err := ParseDocument("time_off.yml", []byte("- just\n- a list\n"))
	want := "time_off.yml: top level is not a mapping of keys to values"
	if err == nil || err.Error() != want {
		t.Fatalf("error = %v, want %q", err, want)
	}
}

func TestEmptyDocumentGrowsSections(t *testing.T) {
	doc := mustParse(t, "")
	Set(Child(doc.Top(), "pontos_facultativos", yaml.MappingNode), "2027-02-08", Plain("off"))
	assertBytes(t, doc, "pontos_facultativos:\n  2027-02-08: off\n")
}

func TestChildTurnsAFlowListIntoABlockList(t *testing.T) {
	doc := mustParse(t, "workers: []\n")
	seq := Child(doc.Top(), "workers", yaml.SequenceNode)
	seq.Content = append(seq.Content, Mapping(Pair{Key: "name", Value: Text("Ana")}, Pair{Key: "end", Value: nil}))
	assertBytes(t, doc, "workers:\n  - name: Ana\n")
}

func TestSetKeepsTheReplacedValuesComment(t *testing.T) {
	doc := mustParse(t, "a: 1 # why\nb: 2\n")
	Set(doc.Top(), "a", Plain("3"))
	assertBytes(t, doc, "a: 3 # why\nb: 2\n")
}

func TestTextQuotesValuesThatWouldReadAsSomethingElse(t *testing.T) {
	doc := mustParse(t, "")
	Set(doc.Top(), "name", Text("Null"))
	Set(doc.Top(), "file_name", Text("2026"))
	Set(doc.Top(), "city", Text("São Paulo"))
	assertBytes(t, doc, "name: \"Null\"\nfile_name: \"2026\"\ncity: São Paulo\n")
}

func mustParse(t *testing.T, content string) Document {
	t.Helper()
	doc, err := ParseDocument("test.yml", []byte(content))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func assertBytes(t *testing.T, doc Document, want string) {
	t.Helper()
	got, err := doc.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("document =\n%s\nwant\n%s", got, want)
	}
}
