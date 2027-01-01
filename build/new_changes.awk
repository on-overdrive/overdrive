# Prints the changes of a section of the changelog that an earlier one does not
# list, with their headings. A change is a bullet with the lines that wrap it,
# compared without regard to where its lines break.
#
#   awk -f build/new_changes.awk earlier.md current.md

function finish_item(    key) {
  if (item == "") return
  key = item
  gsub(/[ \t\r\n]+/, " ", key)
  if (reading_current) {
    if (!(key in listed)) {
      if (heading != "") {
        printf "%s%s\n\n", (printed ? "\n" : ""), heading
        heading = ""
      }
      print item
      printed = 1
    }
  } else {
    listed[key] = 1
  }
  item = ""
}

# Not NR == FNR, which an empty earlier file would mislead.
FNR == 1 { finish_item(); reading_current = (FILENAME == ARGV[2]) }
/^### / { finish_item(); heading = $0; next }
/^[-*+] / { finish_item(); item = $0; next }
/^[ \t]*$/ { finish_item(); next }
item != "" { item = item "\n" $0 }
END { finish_item() }
