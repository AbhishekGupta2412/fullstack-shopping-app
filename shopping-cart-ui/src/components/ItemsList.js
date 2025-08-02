import React, { useState, useEffect, useCallback } from "react";

// Define the API base URL in one place for easy changes.
const API_URL = "http://localhost:8080";

// 1. Receive the onLogout prop here, in addition to the token
const ItemsList = ({ token, onLogout }) => {
  const [items, setItems] = useState([]);

  // Fetches the list of all available items from the server.
  const fetchItems = useCallback(async () => {
    try {
      const response = await fetch(`${API_URL}/items`);
      if (!response.ok) {
        throw new Error("Failed to fetch items.");
      }
      const data = await response.json();
      setItems(data || []);
    } catch (error) {
      console.error(error);
      alert("Could not load shop items. Please try again later.");
    }
  }, []);

  // Load items when the component first renders.
  useEffect(() => {
    fetchItems();
  }, [fetchItems]);

  // Handles adding a selected item to the user's cart.
  const handleAddItemToCart = async (itemId) => {
    try {
      const response = await fetch(`${API_URL}/carts`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          Authorization: `Bearer ${token}`,
        },
        body: JSON.stringify({ item_id: itemId }),
      });

      if (!response.ok) {
        throw new Error("Failed to add item to cart.");
      }
      alert(`Item added to cart!`);
    } catch (error) {
      console.error(error);
      alert("There was a problem adding the item to your cart.");
    }
  };

  // Shows the user's current cart contents in an alert.
  const handleViewCart = async () => {
    try {
      const response = await fetch(`${API_URL}/carts`, {
        headers: { Authorization: `Bearer ${token}` },
      });
      if (!response.ok) {
        throw new Error("Could not fetch cart.");
      }
      const cart = await response.json();

      // Format the items for display in the alert.
      const cartItemsInfo =
        cart.items && cart.items.length > 0
          ? cart.items
              .map((item) => `  - Item ID: ${item.id} (${item.name})`)
              .join("\n")
          : "  (Your cart is empty)";

      window.alert(
        `Cart Details:\n- Cart ID: ${cart.id}\n\nItems:\n${cartItemsInfo}`
      );
    } catch (error) {
      console.error(error);
      alert("Could not retrieve your cart.");
    }
  };

  // Shows the user's past order history in an alert.
  const handleViewOrders = async () => {
    try {
      const response = await fetch(`${API_URL}/orders`, {
        headers: { Authorization: `Bearer ${token}` },
      });
      if (!response.ok) {
        throw new Error("Could not fetch orders.");
      }
      const orders = await response.json();

      // Format the order IDs for display in the alert.
      const orderIds =
        orders && orders.length > 0
          ? orders.map((order) => `  - Order ID: ${order.id}`).join("\n")
          : "  (You have no past orders)";

      window.alert(`Your Order History:\n${orderIds}`);
    } catch (error) {
      console.error(error);
      alert("Could not retrieve your order history.");
    }
  };

  // Converts the current cart into an order.
  const handleCheckout = async () => {
    try {
      const response = await fetch(`${API_URL}/orders`, {
        method: "POST",
        headers: { Authorization: `Bearer ${token}` },
      });
      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.error || "Checkout failed.");
      }
      // Shows a success message upon successful checkout.
      window.alert("Order successful!");
    } catch (error) {
      console.error(error);
      alert(`Checkout Error: ${error.message}`);
    }
  };

  return (
    <div>
      <div className="items-header">
        <button onClick={handleViewCart}>Cart</button>
        <button onClick={handleViewOrders}>Order History</button>
        <button className="checkout" onClick={handleCheckout}>
          Checkout
        </button>
        {/* 2. Add the Logout button here */}
        <button onClick={onLogout}>Logout</button>
      </div>
      <h2>Shop Items</h2>
      <div className="items-list">
        {items &&
          items.map((item) => (
            <div
              key={item.id}
              className="item-card"
              onClick={() => handleAddItemToCart(item.id)}
            >
              <h4>{item.name}</h4>
              <p>Click to add to cart</p>
            </div>
          ))}
      </div>
    </div>
  );
};

export default ItemsList;
