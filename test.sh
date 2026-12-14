#!/usr/bin/env bash
# test.sh: runs each API test one by one and shows the result
# Restart the server before each run (the map and idempotency keys live in memory).
# Run without pauses:  PAUSE=0 ./test.sh

BASE="localhost:8080"
JSON="Content-Type: application/json"
PAUSE="${PAUSE:-1}"

# run "description" <command...>
# Prints a header, runs the command, and shows the output
run() {
  echo
  echo "=================================================="
  echo "▶ $1"
  echo "--------------------------------------------------"
  shift
  "$@"
  echo
  if [ "$PAUSE" = "1" ]; then
    read -p "Press Enter for next test..."
  fi
}

# Sends a body bigger than 1MB (a 2MB title) to the given method + path
big_body() {
  printf '{"title":"%s","author":"X"}' "$(head -c 2000000 /dev/zero | tr '\0' a)" \
    | curl -s -i -X "$1" "$BASE$2" -H "$JSON" --data-binary @- \
    | head -n 20   # show only the start, in case the server echoes something big
}

echo "############ IDEMPOTENCY (Lesson 6) ############"

run "1. Create Dune with key abc123 (expect 201)" \
  curl -s -i -X POST "$BASE/books" -H "$JSON" -H "Idempotency-Key: abc123" \
  -d '{"title":"Dune","author":"Frank Herbert"}'

run "2. Retry, same key + same body (expect 201 + Idempotent-Replayed: true, same ID)" \
  curl -s -i -X POST "$BASE/books" -H "$JSON" -H "Idempotency-Key: abc123" \
  -d '{"title":"Dune","author":"Frank Herbert"}'

run "3. Same key + DIFFERENT body (expect 422)" \
  curl -s -i -X POST "$BASE/books" -H "$JSON" -H "Idempotency-Key: abc123" \
  -d '{"title":"Emma","author":"Jane Austen"}'

run "4. List all books (Dune should appear only ONCE)" \
  curl -s "$BASE/books"

echo
echo "############ STATUS CODES: POST /books (Lesson 7) ############"

run "5. Valid JSON, empty title (expect 422)" \
  curl -s -i -X POST "$BASE/books" -H "$JSON" \
  -d '{"title":"","author":"X"}'

run "6. Valid JSON, title is only spaces (expect 422)" \
  curl -s -i -X POST "$BASE/books" -H "$JSON" \
  -d '{"title":"   ","author":"X"}'

run "7. Broken JSON (expect 400)" \
  curl -s -i -X POST "$BASE/books" -H "$JSON" \
  -d '{"title":'

run "8. Wrong Content-Type: text/plain (expect 415)" \
  curl -s -i -X POST "$BASE/books" -H "Content-Type: text/plain" \
  -d '{"title":"Dune","author":"Frank Herbert"}'

run "9. No Content-Type flag: curl's default is form data (expect 415)" \
  curl -s -i -X POST "$BASE/books" \
  -d '{"title":"Dune","author":"Frank Herbert"}'

run "10. JSON with charset: application/json; charset=utf-8 (expect 201, must be accepted)" \
  curl -s -i -X POST "$BASE/books" -H "Content-Type: application/json; charset=utf-8" \
  -d '{"title":"Emma","author":"Jane Austen"}'

run "11. Body over 1MB (expect 413)" \
  big_body POST /books

echo
echo "############ STATUS CODES: PATCH /books/{id} (Lesson 7) ############"

run "12. Valid update (expect 200)" \
  curl -s -i -X PATCH "$BASE/books/1" -H "$JSON" \
  -d '{"title":"The Alchemist (2nd ed.)"}'

run "13. Update author to empty (expect 422)" \
  curl -s -i -X PATCH "$BASE/books/1" -H "$JSON" \
  -d '{"author":""}'

run "14. No fields sent (expect 422, or 400: explain your choice)" \
  curl -s -i -X PATCH "$BASE/books/1" -H "$JSON" \
  -d '{}'

run "15. Broken JSON (expect 400)" \
  curl -s -i -X PATCH "$BASE/books/1" -H "$JSON" \
  -d '{"title":'

run "16. Wrong Content-Type (expect 415)" \
  curl -s -i -X PATCH "$BASE/books/1" -H "Content-Type: text/plain" \
  -d '{"title":"New"}'

run "17. Book does not exist (expect 404)" \
  curl -s -i -X PATCH "$BASE/books/999" -H "$JSON" \
  -d '{"title":"New"}'

run "18. Body over 1MB (expect 413)" \
  big_body PATCH /books/1

echo
echo "############ OTHER CODES ############"

run "19. Get a missing book (expect 404)" \
  curl -s -i "$BASE/books/999"

run "20. Delete a book (expect 204)" \
  curl -s -i -X DELETE "$BASE/books/2"

run "21. Delete it again (expect 404)" \
  curl -s -i -X DELETE "$BASE/books/2"

run "22. Wrong method: PUT /books (expect 405 + Allow header)" \
  curl -s -i -X PUT "$BASE/books" -H "$JSON" -d '{}'

run "23. Server still alive? List books (expect 200)" \
  curl -s -i "$BASE/books"

run "List is wrapped (expect {\"data\": [...]})" \
  curl -s "$BASE/books"

run "Filter with no match (expect {\"data\": []}, NOT null)" \
  curl -s "$BASE/books?author=Nobody"

run "New book has created_at in RFC 3339 format (expect 201)" \
  curl -s -i -X POST "$BASE/books" -H "$JSON" -d '{"title":"Emma","author":"Jane Austen"}'

run "Wrong method is JSON now (expect 405 + Allow header + JSON body)" \
  curl -s -i -X PUT "$BASE/books" -H "$JSON" -d '{}'

run "Unknown URL is JSON now (expect 404 + JSON body)" \
  curl -s -i "$BASE/nope"

echo
echo "✅ All tests finished."
