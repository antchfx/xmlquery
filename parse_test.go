package xmlquery

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMixedContentAfterChild(t *testing.T) {
	doc, err := Parse(strings.NewReader("<r><a/>b<!--c--><![CDATA[d]]>e<f/>g</r>"))
	if err != nil {
		t.Fatal(err)
	}
	root := FindOne(doc, "/r")
	if got := root.InnerText(); got != "bdeg" {
		t.Fatalf("InnerText = %q, want bdeg", got)
	}
	children := root.ChildNodes()
	if len(children) != 7 {
		t.Fatalf("got %d children, want 7", len(children))
	}
	for i, child := range children {
		if child.Parent != root || i > 0 && child.PrevSibling != children[i-1] {
			t.Fatalf("incorrect links at child %d", i)
		}
	}
}

func BenchmarkParseMixedContentAfterChild(b *testing.B) {
	for _, n := range []int{64, 512, 4096} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			input := "<r><a/>" + strings.Repeat("text<!--note-->", n) + "</r>"
			b.SetBytes(int64(len(input)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := Parse(strings.NewReader(input)); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestLoadURLSuccess(t *testing.T) {
	contentTypes := []string{
		"application/vnd.paos.xml",
		"application/vnd.otps.ct-kip+xml",
		"application/vnd.openxmlformats-package.core-properties+xml",
		"application/CDFX+XML",
		"application/ATXML",
		"application/3gpdash-qoe-report+xml",
		"application/vnd.nokia.pcd+wbxml",
		"image/svg+xml",
		"message/imdn+xml",
		"model/vnd.collada+xml",
		"text/xml-external-parsed-entity",
		"text/xml",
		"aPPLIcaTioN/xMl; charset=UTF-8",
		"application/xhtml+xml",
		"application/xml",
		"text/xmL; charset=UTF-8",
		"application/aTOM+xmL; charset=UTF-8",
		"application/RsS+xmL; charset=UTF-8",
		"application/maTHml+xmL; charset=UTF-8",
		"application/xslt+xmL; charset=UTF-8",
	}

	for _, contentType := range contentTypes {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			s := `<?xml version="1.0"?>
				<parent>
					<child></child>
				</parent>
			`
			w.Header().Set("Content-Type", contentType)
			w.Write([]byte(s))
		}))
		defer server.Close()
		_, err := LoadURL(server.URL)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestLoadURLFailure(t *testing.T) {
	contentTypes := []string{
		"application/pdf",
		"application/json",
		"application/tlsrpt+gzip",
		"application/vnd.3gpp.pic-bw-small",
		"application/vnd.collabio.xodocuments.document-template",
		"application/vnd.ctc-posml",
		"application/vnd.gov.sk.e-form+zip",
		"audio/mp4",
		"audio/vnd.sealedmedia.softseal.mpeg",
		"image/png",
		"image/vnd.adobe.photoshop",
		"message/example",
		"message/vnd.wfa.wsc",
		"model/vnd.usdz+zip",
		"model/vnd.valve.source.compiled-map",
		"multipart/signed",
		"text/css",
		"text/html",
		"video/quicktime",
		"video/JPEG",
	}

	for _, contentType := range contentTypes {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", contentType)
		}))
		defer server.Close()
		_, err := LoadURL(server.URL)
		if err != nil && err.Error() == fmt.Sprintf("invalid XML document(%s)", contentType) {
			return
		}

		t.Fatalf("Want invalid XML document(%s), got %v", contentType, err)
	}
}

func TestDefaultNamespace_1(t *testing.T) {
	s := `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
	<svg
	   xmlns:svg="http://www.w3.org/2000/svg"
	   xmlns="http://www.w3.org/2000/svg"
	>
	   <text xml:space="preserve">
		  <tspan>Multiline</tspan>
		  <tspan>Multiline text</tspan>
	   </text>
	</svg>`

	doc, err := Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	if n := FindOne(doc, "//svg"); n == nil {
		t.Fatal("should find a `svg` but got nil")
	}
	list := Find(doc, "//tspan")
	if found, expected := len(list), 2; found != expected {
		t.Fatalf("should found %d tspan but found %d", expected, found)
	}
}

func TestDefaultNamespace_2(t *testing.T) {
	s := `<?xml version="1.0" encoding="UTF-8" standalone="no"?>
	<svg
	   xmlns="http://www.w3.org/2000/svg"
	   xmlns:svg="http://www.w3.org/2000/svg"
	>
	   <text xml:space="preserve">
		  <tspan>Multiline</tspan>
		  <tspan>Multiline text</tspan>
	   </text>
	</svg>`

	doc, err := Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	if n := FindOne(doc, "//svg"); n == nil {
		t.Fatal("should find a `svg` but got nil")
	}
	list := Find(doc, "//tspan")
	if found, expected := len(list), 2; found != expected {
		t.Fatalf("should found %d tspan but found %d", expected, found)
	}
}

func TestDefaultNamespace_3(t *testing.T) {
	// https://github.com/antchfx/xmlquery/issues/67
	// Use the duplicate xmlns on the children element
	s := `<?xml version='1.0' encoding='UTF-8'?>
	<bk:books xmlns:bk="urn:loc.gov:books">
		<bk:book>
			<title>book 2</title>
		</bk:book>
		<bk:book>
			<title xmlns="urn:loc.gov:books">book 2</title>
		</bk:book>
	</bk:books>
`
	doc, err := Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	list := Find(doc, `/bk:books/bk:book`)
	if found, expected := len(list), 2; found != expected {
		t.Fatalf("should found %d bk:book but found %d", expected, found)
	}
}

func TestDuplicateNamespaceURL(t *testing.T) {
	s := `<?xml version='1.0' encoding='UTF-8'?>
	<S:Envelope
		xmlns:S="http://schemas.xmlsoap.org/soap/envelope/">
		<S:Body test="1">
			<ns2:Fault
				xmlns:ns2="http://schemas.xmlsoap.org/soap/envelope/"
				xmlns:ns3="http://www.w3.org/2003/05/soap-envelope">
				<faultcode>ns2:Client</faultcode>
				<faultstring>This is a client fault</faultstring>
			</ns2:Fault>
		</S:Body>
	</S:Envelope>`
	doc, err := Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	n2 := FindOne(doc, `//S:Envelope/S:Body/ns2:Fault/faultcode`)
	if n2 == nil {
		t.Fatalf("should fount one but nil")
	}
}

func TestNamespaceURL(t *testing.T) {
	s := `
<?xml version="1.0"?>
<rss version="2.0" xmlns="http://www.example.com/" xmlns:dc="https://purl.org/dc/elements/1.1/">
<!-- author -->
<dc:creator><![CDATA[Richard ]]><![CDATA[Lawler]]></dc:creator>
<dc:identifier>21|22021348</dc:identifier>
</rss>
	`
	doc, err := Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	top := FindOne(doc, "//rss")
	if top == nil {
		t.Fatal("rss feed invalid")
	}
	node := FindOne(top, "dc:creator")
	if node.Prefix != "dc" {
		t.Fatalf("expected node prefix name is dc but is=%s", node.Prefix)
	}
	if node.NamespaceURI != "https://purl.org/dc/elements/1.1/" {
		t.Fatalf("dc:creator != %s", node.NamespaceURI)
	}
	if strings.Index(top.InnerText(), "author") > 0 {
		t.Fatalf("InnerText() include comment node text")
	}
	if !strings.Contains(top.OutputXML(true), "author") {
		t.Fatal("OutputXML shoud include comment node,but not")
	}
}

func TestMultipleProcInst(t *testing.T) {
	s := `<?xml version="1.0" encoding="UTF-8"?>
<?xml-stylesheet type="text/xsl" media="screen" href="/~d/styles/rss2full.xsl"?>
<?xml-stylesheet type="text/css" media="screen" href="http://feeds.reuters.com/~d/styles/itemcontent.css"?>
<rss xmlns:feedburner="http://rssnamespace.org/feedburner/ext/1.0" version="2.0">
</rss>
	`
	doc, err := Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}

	node := doc.FirstChild // <?xml ?>
	if node.Data != "xml" {
		t.Fatal("node.Data != xml")
	}
	node = node.NextSibling // New Line
	node = node.NextSibling // <?xml-stylesheet?>
	if node.Data != "xml-stylesheet" {
		t.Fatal("node.Data != xml-stylesheet")
	}
}

func TestProcInstAttributes(t *testing.T) {
	tests := []struct {
		name string
		inst string
		want string
	}{
		{"space", `version="1.0" encoding="UTF-8"`, `[version=1.0][encoding=UTF-8]`},
		{"newline", "version=\"1.0\"\nencoding=\"UTF-8\"", `[version=1.0][encoding=UTF-8]`},
		{"tab", "version=\"1.0\"\tencoding='UTF-8'", `[version=1.0][encoding=UTF-8]`},
		{"CRLF and indent", "version='1.0'\r\n\tencoding='UTF-8'\r\n", `[version=1.0][encoding=UTF-8]`},
		{"space around equals", `version = "1.0" encoding= 'UTF-8' standalone ="yes"`, `[version=1.0][encoding=UTF-8][standalone=yes]`},
		{"newline around equals", "version\n=\n\"1.0\"", `[version=1.0]`},
		{"space in value", `title="My Style" alt='a  b' href="a.xsl"`, `[title=My Style][alt=a  b][href=a.xsl]`},
		{"markup in value", `a="x > y" b='p = q' c="d='e f'"`, `[a=x > y][b=p = q][c=d='e f']`},
		{"empty value", `a="" b='' c="d"`, `[a=][b=][c=d]`},
		{"repeated name", `a="1" a="2"`, `[a=1]`},
		// Data that is not a list of quoted attributes.
		{"unquoted", `a=b c=d=e`, `[a=b][c=d=e]`},
		{"no value", `a b= c="d"`, `[b=][c=d]`},
		{"no name", `="a" =b c="d"`, `[c=d]`},
		{"unclosed quote", `a="b c`, `[a=b]`},
		{"unclosed quote before attribute", `a="b c="d"`, `[a=b][c=d]`},
		{"text after quote", `a="b"; c="d"`, `[a=b";][c=d]`},
		{"code", `echo 1; if ($a == "b c") $d = 2;`, ``},
		{"empty", ``, ``},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := "<root><?pi " + tt.inst + "?></root>"
			doc, err := Parse(strings.NewReader(s))
			if err != nil {
				t.Fatal(err)
			}
			pi := doc.LastChild.FirstChild
			var got string
			for _, attr := range pi.Attr {
				got += "[" + attr.Name.Local + "=" + attr.Value + "]"
			}
			if got != tt.want {
				t.Errorf("attributes: expected %q but got %q", tt.want, got)
			}
			// The instruction itself is always written back as it was read.
			inst := strings.TrimSpace(tt.inst)
			want := "<?pi " + inst + "?>"
			if inst == "" {
				want = "<?pi?>"
			}
			if got := pi.OutputXML(true); got != want {
				t.Errorf("output: expected %q but got %q", want, got)
			}
		})
	}
}

func TestDeclarationWhitespace(t *testing.T) {
	want := `<?xml version="1.0" encoding="UTF-8"?><a><b>c</b></a>`
	for _, declaration := range []string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		"<?xml version=\"1.0\"\nencoding=\"UTF-8\"?>",
		"<?xml version='1.0'\r\n\tencoding='UTF-8' ?>",
		`<?xml version = "1.0" encoding = "UTF-8"?>`,
	} {
		s := declaration + `<a><b>c</b></a>`
		doc, err := Parse(strings.NewReader(s))
		if err != nil {
			t.Fatalf("%q: %v", s, err)
		}
		got := doc.OutputXML(true)
		if got != want {
			t.Errorf("%q: expected %q but got %q", s, want, got)
		}
		doc, err = Parse(strings.NewReader(got))
		if err != nil {
			t.Errorf("%q: output does not parse: %v", s, err)
		} else if again := doc.OutputXML(true); again != want {
			t.Errorf("%q: expected %q after a second pass but got %q", s, want, again)
		}

		sp, err := CreateStreamParser(strings.NewReader(s), "/a/b")
		if err != nil {
			t.Fatal(err)
		}
		n, err := sp.Read()
		if err != nil {
			t.Fatalf("%q: %v", s, err)
		}
		if got := GetRoot(n).FirstChild.SelectAttr("encoding"); got != "UTF-8" {
			t.Errorf("%q: expected stream encoding UTF-8 but got %q", s, got)
		}
	}
}

func TestParse(t *testing.T) {
	s := `<?xml version="1.0" encoding="UTF-8"?>
<bookstore>
<book>
  <title lang="en">Harry Potter</title>
  <price>29.99</price>
</book>
<book>
  <title lang="en">Learning XML</title>
  <price>39.95</price>
</book>
</bookstore>`
	root, err := Parse(strings.NewReader(s))
	if err != nil {
		t.Error(err)
	}
	if root.Type != DocumentNode {
		t.Fatal("top node of tree is not DocumentNode")
	}

	declarNode := root.FirstChild
	if declarNode.Type != DeclarationNode {
		t.Fatal("first child node of tree is not DeclarationNode")
	}

	if declarNode.Attr[0].Name.Local != "version" && declarNode.Attr[0].Value != "1.0" {
		t.Fatal("version attribute not expected")
	}

	bookstore := root.LastChild
	if bookstore.Data != "bookstore" {
		t.Fatal("bookstore elem not found")
	}
	if bookstore.FirstChild.Data != "\n" {
		t.Fatal("first child node of bookstore is not empty node(\n)")
	}
	books := childNodes(bookstore, "book")
	if len(books) != 2 {
		t.Fatalf("expected book element count is 2, but got %d", len(books))
	}
	// first book element
	testNode(t, findNode(books[0], "title"), "title")
	testAttr(t, findNode(books[0], "title"), "lang", "en")
	testValue(t, findNode(books[0], "price").InnerText(), "29.99")
	testValue(t, findNode(books[0], "title").InnerText(), "Harry Potter")

	// second book element
	testNode(t, findNode(books[1], "title"), "title")
	testAttr(t, findNode(books[1], "title"), "lang", "en")
	testValue(t, findNode(books[1], "price").InnerText(), "39.95")

	testValue(t, books[0].OutputXMLWithOptions(WithOutputSelf(), WithoutPreserveSpace()), `<book><title lang="en">Harry Potter</title><price>29.99</price></book>`)
}

func TestMissDeclaration(t *testing.T) {
	s := `<AAA>
		<BBB></BBB>
		<CCC></CCC>
	</AAA>`
	doc, err := Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	node := FindOne(doc, "//AAA")
	if node == nil {
		t.Fatal("//AAA is nil")
	}
}

func TestNonXMLParse(t *testing.T) {
	s := `{"a":null}`
	doc, err := Parse(strings.NewReader(s))
	if err == nil || doc != nil {
		t.Fatal(err)
	}
}

func TestMissingNamespace(t *testing.T) {
	s := `<root>
	<myns:child id="1">value 1</myns:child>
	<myns:child id="2">value 2</myns:child>
  </root>`
	_, err := Parse(strings.NewReader(s))
	if err == nil {
		t.Fatal("err is nil, want got invalid XML document")
	}
}

func TestTooNested(t *testing.T) {
	s := `<?xml version="1.0" encoding="UTF-8"?>
	<!-- comment here-->
    <AAA>
        <BBB>
            <DDD>
                <CCC>
                    <DDD/>
                    <EEE/>
                </CCC>
            </DDD>
        </BBB>
        <CCC>
            <DDD>
                <EEE>
                    <DDD>
                        <FFF/>
                    </DDD>
                </EEE>
            </DDD>
        </CCC>
     </AAA>`
	root, err := Parse(strings.NewReader(s))
	if err != nil {
		t.Error(err)
	}
	aaa := findNode(root, "AAA")
	if aaa == nil {
		t.Fatal("AAA node not exists")
	}
	ccc := aaa.LastChild.PrevSibling
	if ccc.Data != "CCC" {
		t.Fatalf("expected node is CCC,but got %s", ccc.Data)
	}
	bbb := ccc.PrevSibling.PrevSibling
	if bbb.Data != "BBB" {
		t.Fatalf("expected node is bbb,but got %s", bbb.Data)
	}
	ddd := findNode(bbb, "DDD")
	testNode(t, ddd, "DDD")
	testNode(t, ddd.LastChild.PrevSibling, "CCC")
}

func TestAttributeWithNamespace(t *testing.T) {
	s := `<?xml version="1.0" encoding="UTF-8"?><root xmlns:n1="http://www.w3.org">
   <good a="1" b="2" />
   <good a="1" n1:a="2" /></root>`
	doc, _ := Parse(strings.NewReader(s))
	n := FindOne(doc, "//good[@n1:a='2']")
	if n == nil {
		t.Fatal("n is nil")
	}
}

func TestIllegalAttributeChars(t *testing.T) {
	s := `<MyTag attr="If a&lt;b &amp; b&lt;c then a&lt;c, it&#39;s obvious"></MyTag>`
	doc, _ := Parse(strings.NewReader(s))
	e := "If a<b & b<c then a<c, it's obvious"
	if n := FindOne(doc, "//MyTag/@attr"); n.InnerText() != e {
		t.Fatalf("MyTag expected: %s but got: %s", e, n.InnerText())
	}
	if g := doc.LastChild.OutputXML(true); g != s {
		t.Fatalf("not expected body: %s", g)
	}
}

func TestCharData(t *testing.T) {
	s := `
<?xml version="1.0"?>
<rss version="2.0" xmlns="http://www.example.com/" xmlns:dc="https://purl.org/dc/elements/1.1/">
<dc:creator><![CDATA[Richard Lawler]]></dc:creator>
</rss>
	`
	doc, err := Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	top := FindOne(doc, "//rss")
	if top == nil {
		t.Fatal("rss feed invalid")
	}
	node := FindOne(top, "dc:creator")
	if node.Prefix != "dc" {
		t.Fatalf("expected node prefix name is dc but is=%s", node.Prefix)
	}
	cdata := node.FirstChild
	if cdata == nil || cdata.Type != CharDataNode {
		t.Fatalf("expected cdata child, received %d", cdata.Type)
	}

	testValue(t, cdata.InnerText(), "Richard Lawler")
}

func TestStreamParser_InvalidXPath(t *testing.T) {
	sp, err := CreateStreamParser(strings.NewReader(""), "[invalid")
	if err == nil || err.Error() != "invalid streamElementXPath '[invalid', err: expression must evaluate to a node-set" {
		t.Fatalf("got non-expected error: %v", err)
	}
	if sp != nil {
		t.Fatal("expected nil for sp, but got none-nil value")
	}

	sp, err = CreateStreamParser(strings.NewReader(""), ".", "[invalid")
	if err == nil || err.Error() != "invalid streamElementFilter '[invalid', err: expression must evaluate to a node-set" {
		t.Fatalf("got non-expected error: %v", err)
	}
	if sp != nil {
		t.Fatal("expected nil for sp, but got none-nil value")
	}
}

func testOutputXML(t *testing.T, msg string, expectedXML string, n *Node) {
	if n.OutputXMLWithOptions(WithOutputSelf(), WithoutPreserveSpace()) != expectedXML {
		t.Fatalf("%s, expected XML: '%s', actual: '%s'", msg, expectedXML, n.OutputXML(true))
	}
}

func TestStreamParser_Success1(t *testing.T) {
	s := `
	<ROOT>
		<AAA>
			<CCC>c1</CCC>
			<BBB>b1</BBB>
			<DDD>d1</DDD>
			<BBB>b2<ZZZ z="1">z1</ZZZ></BBB>
			<BBB>b3</BBB>
		</AAA>
		<ZZZ>
			<BBB>b4</BBB>
			<BBB>b5</BBB>
			<CCC>c3</CCC>
		</ZZZ>
	</ROOT>`

	sp, err := CreateStreamParser(strings.NewReader(s), "/ROOT/*/BBB", "/ROOT/*/BBB[. != 'b3']")
	if err != nil {
		t.Fatal(err.Error())
	}

	// First `<BBB>` read
	n, err := sp.Read()
	if err != nil {
		t.Fatal(err.Error())
	}
	testOutputXML(t, "first call result", `<BBB>b1</BBB>`, n)
	testOutputXML(t, "doc after first call",
		`<?xml version="1.0"?><ROOT><AAA><CCC>c1</CCC><BBB>b1</BBB></AAA></ROOT>`, findRoot(n))

	// Second `<BBB>` read
	n, err = sp.Read()
	if err != nil {
		t.Fatal(err.Error())
	}
	testOutputXML(t, "second call result", `<BBB>b2<ZZZ z="1">z1</ZZZ></BBB>`, n)
	testOutputXML(t, "doc after second call",
		`<?xml version="1.0"?><ROOT><AAA><DDD>d1</DDD><BBB>b2<ZZZ z="1">z1</ZZZ></BBB></AAA></ROOT>`, findRoot(n))

	// Third `<BBB>` read (Note we will skip 'b3' since the streamElementFilter excludes it)
	n, err = sp.Read()
	if err != nil {
		t.Fatal(err.Error())
	}
	testOutputXML(t, "third call result", `<BBB>b4</BBB>`, n)
	// Note the inclusion of `<BBB>b3</BBB>` in the document? This is because `<BBB>b3</BBB>` has
	// been filtered out and is not our target node, thus it is considered just like any other
	// non target nodes such as `<CCC>`` or `<DDD>`
	testOutputXML(t, "doc after third call",
		`<?xml version="1.0"?><ROOT><AAA></AAA><ZZZ><BBB>b4</BBB></ZZZ></ROOT>`,
		findRoot(n))

	// Fourth `<BBB>` read
	n, err = sp.Read()
	if err != nil {
		t.Fatal(err.Error())
	}
	testOutputXML(t, "fourth call result", `<BBB>b5</BBB>`, n)
	testOutputXML(t, "doc after fourth call",
		`<?xml version="1.0"?><ROOT><AAA></AAA><ZZZ><BBB>b5</BBB></ZZZ></ROOT>`,
		findRoot(n))

	_, err = sp.Read()
	if err != io.EOF {
		t.Fatalf("io.EOF expected, but got %v", err)
	}
}

func TestStreamParser_Success2(t *testing.T) {
	s := `
	<AAA>
		<CCC>c1</CCC>
		<BBB>b1</BBB>
		<DDD>d1</DDD>
		<BBB>b2</BBB>
		<CCC>c2</CCC>
	</AAA>`

	sp, err := CreateStreamParser(strings.NewReader(s), "/AAA/CCC | /AAA/DDD")
	if err != nil {
		t.Fatal(err.Error())
	}

	// First Read() should return c1
	n, err := sp.Read()
	if err != nil {
		t.Fatal(err.Error())
	}
	testOutputXML(t, "first call result", `<CCC>c1</CCC>`, n)
	testOutputXML(t, "doc after first call", `<?xml version="1.0"?><AAA><CCC>c1</CCC></AAA>`, findRoot(n))

	// Second Read() should return d1
	n, err = sp.Read()
	if err != nil {
		t.Fatal(err.Error())
	}
	testOutputXML(t, "second call result", `<DDD>d1</DDD>`, n)
	testOutputXML(t, "doc after second call",
		`<?xml version="1.0"?><AAA><BBB>b1</BBB><DDD>d1</DDD></AAA>`, findRoot(n))

	// Third call should return c2
	n, err = sp.Read()
	if err != nil {
		t.Fatal(err.Error())
	}
	testOutputXML(t, "third call result", `<CCC>c2</CCC>`, n)
	testOutputXML(t, "doc after third call",
		`<?xml version="1.0"?><AAA><BBB>b2</BBB><CCC>c2</CCC></AAA>`, findRoot(n))

	_, err = sp.Read()
	if err != io.EOF {
		t.Fatalf("io.EOF expected, but got %v", err)
	}
}

func TestCDATA(t *testing.T) {
	s := `
	<AAA>
		<CCC><![CDATA[c1]]></CCC>
	</AAA>`

	sp, err := CreateStreamParser(strings.NewReader(s), "/AAA/CCC")
	if err != nil {
		t.Fatal(err.Error())
	}

	n, err := sp.Read()
	if err != nil {
		t.Fatal(err.Error())
	}
	testOutputXML(t, "first call result", `<CCC><![CDATA[c1]]></CCC>`, n)
}

func TestXMLPreservation(t *testing.T) {
	s := `
	<?xml version="1.0" encoding="UTF-8"?>
	<AAA>
		<CCC><![CDATA[c1]]></CCC>
	</AAA>`

	doc, err := Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}

	testOutputXML(t, "first call result",
		`<?xml version="1.0" encoding="UTF-8"?><AAA><CCC><![CDATA[c1]]></CCC></AAA>`, doc)
}

func TestStreamParser_DefaultNamespace(t *testing.T) {
	s := `
	<Objects xmlns="http://example.com/schema/2007/someschema">
		<Object id="ObjectA">ObjectA</Object>
		<Object id="ObjectB">ObjectB</Object>
		<Object id="ObjectC">ObjectD</Object>
	</Objects>`

	sp, err := CreateStreamParser(strings.NewReader(s), "//Objects/*[namespace-uri()=\"http://example.com/schema/2007/someschema\" and local-name()=\"Object\"]")
	if err != nil {
		t.Fatal(err.Error())
	}

	n, err := sp.Read()
	if err != nil {
		t.Fatal(err.Error())
	}

	var x = `<Object id="ObjectA">ObjectA</Object>`
	testOutputXML(t, "first call result", x, n)

	n, err = sp.Read()
	if err != nil {
		t.Fatal(err.Error())
	}

	x = `<Object id="ObjectB">ObjectB</Object>`
	testOutputXML(t, "second call result", x, n)

	n, err = sp.Read()
	if err != nil {
		t.Fatal(err.Error())
	}

	x = `<Object id="ObjectC">ObjectD</Object>`
	testOutputXML(t, "third call result", x, n)
}

func TestDirective(t *testing.T) {
	s := `<?xml version="1.0" encoding="UTF-8"?>
	<!DOCTYPE Workspace>
	<Workspace xmlns="http://www.qlcplus.org/Workspace" CurrentWindow="FixtureManager">
	  <Creator>
		<Name>Q Light Controller Plus</Name>
		<Version>4.12.3</Version>
	  </Creator>
	</Workspace>`
	doc, err := Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err.Error())
	}

	top := doc.FirstChild
	n := top.NextSibling.NextSibling
	if n == nil {
		t.Error("should be not nil, but got nil")
		return
	}
	if v := n.Type; v != NotationNode {
		t.Errorf("expected the node type is NotationNode, but got %d", v)
	}
	if expected, val := `<!DOCTYPE Workspace>`, n.OutputXML(true); expected != val {
		t.Errorf("expected %s but got %s", expected, val)
	}

	list := Find(doc, `//*`)
	if m := len(list); m != 4 {
		t.Errorf("expected count is 4 but got %d", m)
	}
}

func TestLineNumbers(t *testing.T) {
	s := `<?xml version="1.0" encoding="UTF-8"?>
<bookstore>
<book id="1" 
      category="fiction"
      available="true">
  <title lang="en">Harry Potter</title>
  <price>29.99</price>
</book>
</bookstore>`

	doc, err := ParseWithOptions(strings.NewReader(s), ParserOptions{WithLineNumbers: true})
	if err != nil {
		t.Fatal(err)
	}

	// Test XML declaration line number
	declaration := doc.FirstChild
	if declaration.Type != DeclarationNode {
		t.Fatal("first child should be declaration node")
	}
	if declaration.LineNumber != 1 {
		t.Errorf("declaration should be on line 1, got line %d", declaration.LineNumber)
	}

	// Test root element line number
	bookstore := doc.LastChild
	if bookstore.Data != "bookstore" {
		t.Fatal("root element should be bookstore")
	}
	if bookstore.LineNumber != 2 {
		t.Errorf("bookstore should be on line 2, got line %d", bookstore.LineNumber)
	}

	// Test book element with multi-line attributes
	book := FindOne(doc, "//book")
	if book == nil {
		t.Fatal("book element not found")
	}
	if book.LineNumber != 3 {
		t.Errorf("book element should be on line 3, got line %d", book.LineNumber)
	}

	// Verify attributes are present
	if len(book.Attr) != 3 {
		t.Errorf("expected 3 attributes, got %d", len(book.Attr))
	}

	// Test title element
	title := FindOne(book, "title")
	if title == nil {
		t.Fatal("title element not found")
	}
	if title.LineNumber != 6 {
		t.Errorf("title should be on line 6, got line %d", title.LineNumber)
	}
}

func TestLineNumberForMultilineText(t *testing.T) {
	s := "<root>first line\nsecond line</root>"
	doc, err := ParseWithOptions(strings.NewReader(s), ParserOptions{WithLineNumbers: true})
	if err != nil {
		t.Fatal(err)
	}
	text := doc.LastChild.FirstChild
	if text.Type != TextNode {
		t.Fatalf("expected text node, got %v", text.Type)
	}
	if text.LineNumber != 1 {
		t.Errorf("text starts on line 1, got line %d", text.LineNumber)
	}
}

func TestProcessingInstructionStructure(t *testing.T) {
	t.Run("Document1", func(t *testing.T) {
		xml := `<?xml version="1.0" encoding="UTF-8"?><item><para>first</para><?xe-change-remove-start?><item><para>second</para></item></item>`
		doc, err := Parse(strings.NewReader(xml))
		if err != nil {
			t.Fatalf("Failed to parse document1: %v", err)
		}

		output := doc.OutputXML(false)
		if output != xml {
			t.Errorf("Document1 output mismatch:\nExpected: %s\nGot: %s", xml, output)
		}
	})

	t.Run("Document2", func(t *testing.T) {
		xml := `<?xml version="1.0" encoding="UTF-8"?><list><item><para><?xe-change-remove-start?></para></item></list>`
		doc, err := Parse(strings.NewReader(xml))
		if err != nil {
			t.Fatalf("Failed to parse document2: %v", err)
		}

		output := doc.OutputXML(false)
		if output != xml {
			t.Errorf("Document2 output mismatch:\nExpected: %s\nGot: %s", xml, output)
		}
	})
}

func TestLeadingCommentAndDoctypeWithoutDeclaration(t *testing.T) {
	// Without an XML declaration, a comment or DOCTYPE before the document
	// element was attached as a sibling of the document node and lost.
	s := `<!-- a --><!DOCTYPE r><!-- b --><r><!-- c --></r><!-- d -->`
	doc, err := Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	var types []NodeType
	for n := doc.FirstChild; n != nil; n = n.NextSibling {
		types = append(types, n.Type)
	}
	want := []NodeType{CommentNode, NotationNode, CommentNode, ElementNode, CommentNode}
	if len(types) != len(want) {
		t.Fatalf("expected document children %v, got %v", want, types)
	}
	for i := range want {
		if types[i] != want[i] {
			t.Fatalf("expected document children %v, got %v", want, types)
		}
	}
	if got := doc.OutputXML(true); got != s {
		t.Errorf("expected %s, got %s", s, got)
	}
	if n := len(Find(doc, "//comment()")); n != 4 {
		t.Errorf("expected 4 comments, got %d", n)
	}
	if n := FindOne(doc, "/r"); n == nil || n.FirstChild == nil || n.FirstChild.Type != CommentNode {
		t.Errorf("expected /r to keep its comment child")
	}
}

func TestLeadingCommentWithWhitespace(t *testing.T) {
	s := "<!--x-->\r\n<a>t</a>\n"
	doc, err := Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	if doc.FirstChild == nil || doc.FirstChild.Type != CommentNode || doc.FirstChild.Data != "x" {
		t.Fatalf("expected the leading comment as the first document child, got %v", doc.OutputXML(true))
	}
	if got, want := doc.FirstChild.NextSibling.NextSibling.Data, "a"; got != want {
		t.Errorf("expected the element after the comment and the whitespace, got %q", got)
	}
	if got := FindOne(doc, "/a").InnerText(); got != "t" {
		t.Errorf("expected t, got %q", got)
	}
}

func TestPrefixAndCDATAWithDeclaredCharset(t *testing.T) {
	s := `<?xml version="1.0" encoding="ISO-8859-1"?>` +
		"<a:r xmlns:a=\"urn:test\"><a:x>caf\xe9</a:x><y><![CDATA[<b>]]></y></a:r>"
	expected := `<a:r xmlns:a="urn:test"><a:x>café</a:x><y><![CDATA[<b>]]></y></a:r>`

	doc, err := Parse(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	testValue(t, doc.LastChild.OutputXML(true), expected)
	testValue(t, len(Find(doc, "//a:x")), 1)

	sp, err := CreateStreamParser(strings.NewReader(s), "//a:x")
	if err != nil {
		t.Fatal(err)
	}
	n, err := sp.Read()
	if err != nil {
		t.Fatal(err)
	}
	testValue(t, n.OutputXML(true), `<a:x>café</a:x>`)
}

func TestOutputXMLEditedCDATAWithNestedTerminator(t *testing.T) {
	const src = `<root><![CDATA[before]]></root>`
	doc, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	root := FindOne(doc, "/root")
	cd := root.FirstChild
	if cd == nil || cd.Type != CharDataNode {
		t.Fatalf("expected CharDataNode, got %+v", cd)
	}

	const payload = `<note><![CDATA[one & two]]></note>]]]]><tail/>`
	cd.Data = payload

	out := doc.OutputXML(false)
	var got string
	if err := xml.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("invalid XML %q: %v", out, err)
	}
	if got != payload {
		t.Fatalf("decoded %q, want %q", got, payload)
	}

	doc2, err := Parse(strings.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if n := FindOne(doc2, "/root/tail"); n != nil {
		t.Fatal("CDATA content leaked into markup")
	}

	old := `<root><![CDATA[` + payload + `]]></root>`
	if err := xml.Unmarshal([]byte(old), &got); err == nil {
		t.Errorf("expected xml.Unmarshal to reject the pre-fix output: %q", old)
	} else {
		t.Logf("old=%s err=%v", old, err)
	}
}
