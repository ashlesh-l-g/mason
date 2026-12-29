Write the handler `updateProduct`. It answers PATCH requests to `/products/{id}` and changes some of a product's fields.

Follow these steps in order. Whenever a step reports an error, send that error, stop, and leave the stored product unchanged.

1. Read the ID from the address. If it is not a whole number, or is less than 1, report status 400 with the message "invalid id".
2. Find the product. If it does not exist, report status 404 with the message "product not found".
3. Read the request body as JSON. It may contain a name, a price and a stock amount. Each of them is optional, and you must be able to tell a missing field apart from one that was sent as zero or as empty text. If the body is not valid JSON, report status 400 with the message "invalid JSON".
4. If none of the three fields was sent, report status 400 with the message "nothing to update".
5. If a name was sent, remove spaces from its start and end. If it is then empty, report status 400 with the message "name is required".
6. If a price was sent and it is zero or less, report status 400 with the message "price must be positive".
7. If a stock amount was sent and it is less than zero, report status 400 with the message "stock must not be negative".
8. Change only the fields that were sent. All other fields keep their current values.
9. Save the product and send it with status 200.
