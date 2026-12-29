Write everything needed for orders: a function `registerOrders` that connects the three addresses below to their handlers, and the three handlers. `server.go` already calls `registerOrders`.

In every handler, follow the steps in order. Whenever a step reports an error, send that error and stop.

**Create an order: POST to `/orders`**

1. Read the request body as JSON. It contains a product ID and a quantity. If the body is not valid JSON, report status 400 with the message "invalid JSON".
2. If the quantity is less than 1, report status 400 with the message "quantity must be at least 1".
3. Find the product. If it does not exist, report status 404 with the message "product not found".
4. If the quantity is more than the product's stock, report status 409 with the message "not enough stock".
5. Reduce the product's stock by the quantity and save the product.
6. Set the order's total to the product's price multiplied by the quantity. Ignore any total sent in the request.
7. Save the order and send it with status 201.

**Read an order: GET to `/orders/{id}`**

1. Read the ID from the address. If it is not a whole number, or is less than 1, report status 400 with the message "invalid id".
2. Find the order. If it does not exist, report status 404 with the message "order not found".
3. Send the order with status 200.

**Cancel an order: DELETE to `/orders/{id}`**

1. Check the ID and find the order, with the same errors as when reading an order.
2. If the order's product still exists, add the order's quantity back to its stock and save the product.
3. Remove the order.
4. Send status 204 with no body.
