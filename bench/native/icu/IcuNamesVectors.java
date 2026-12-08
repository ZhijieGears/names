// Differential reference for the readings of parsePersonNames in Chinese: the CLDR transform Han-Latin/Names of
// ICU4J 77.1 (https://github.com/unicode-org/icu; Unicode License V3) on the value of every case of
// tests/cases/parsePersonNames.json that asks for a reading of a name in Han characters, one vector per case in the
// same order, written to tests/sources/icu/readings.json, which sources_test.go compares with the Gear's reading.
// Run from the repository root, with icu4j-77.1.jar from Maven Central
// (https://repo1.maven.org/maven2/com/ibm/icu/icu4j/77.1/icu4j-77.1.jar, sha1 38693cf0b1d7362a8b726af74dc06026a7c23809):
// java -cp icu4j-77.1.jar bench/native/icu/IcuNamesVectors.java tests/cases/parsePersonNames.json >
// tests/sources/icu/readings.json
import com.ibm.icu.text.Transliterator;
import com.ibm.icu.util.VersionInfo;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.List;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

public class IcuNamesVectors {
  public static void main(String[] args) throws Exception {
    String json = Files.readString(Path.of(args[0]));
    // The case file is written one field per line (indent 1); values and reading params are read with patterns
    // to need no JSON library beside ICU4J.
    Pattern value = Pattern.compile("\"value\": \"([^\"]*)\"");
    Transliterator names = Transliterator.getInstance("Han-Latin/Names");
    List<String> vectors = new ArrayList<>();
    for (String c : json.split("\n  \\{")) {
      Matcher m = value.matcher(c);
      if (!m.find() || !c.contains("\"reading\": true") || !m.group(1).matches("\\p{IsHan}+( \\p{IsHan}+)?")) {
        continue;
      }
      String v = m.group(1);
      boolean tones = !c.contains("\"tones\": false");
      String out = names.transliterate(v.replace(" ", ""));
      if (!tones) {
        out = Transliterator.getInstance("NFD; [\\u0300\\u0301\\u0304\\u030C] Remove; NFC").transliterate(out);
      }
      String params = tones ? "{\"reading\": true}" : "{\"reading\": true, \"tones\": false}";
      vectors.add("  {\"value\": \"" + v + "\", \"params\": " + params + ", \"reading\": \"" + out + "\"}");
    }
    System.out.println("{\"reference\": {\"name\": \"ICU Han-Latin/Names\", \"version\": \"" + VersionInfo.ICU_VERSION
        + "\", \"runtime\": \"Java " + Runtime.version().feature() + "\", \"settings\": \"Transliterator.getInstance(Han-Latin/Names) on the value without spaces; tone marks removed when the case asks for no tones\"},");
    System.out.println(" \"vectors\": [\n" + String.join(",\n", vectors) + "\n ]}");
  }
}
