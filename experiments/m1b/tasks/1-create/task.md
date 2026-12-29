Write the handler `createProduct`. It answers POST requests to `/products` and adds a new product.

Follow these steps in order. Whenever a step reports an error, send that error and stop.

1. Read the request body as JSON. It contains a name, a price and a stock amount. If the body is not valid JSON, report status 400 with the message "invalid JSON".
2. Remove spaces from the start and end of the name.
3. If the name is now empty, report status 400 with the message "name is required".
4. If the name is longer than 50 characters, report status 400 with the message "name is too long".
5. If the price is zero or less, report status 400 with the message "price must be positive".
6. If the stock is less than zero, report status 400 with the message "stock must not be negative".
7. Look through the existing products. If one has the same name, treating upper and lower case letters as equal, report status 409 with the message "name already exists".
8. Save the product.
9. Set the response header `Location` to `/products/` followed by the new product's ID.
10. Send the saved product with status 201.
