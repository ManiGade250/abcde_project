import React, { useEffect, useState } from "react";

export default function Shop({ token }: any) {
  const [items, setItems] = useState<any[]>([]);

  useEffect(() => {
    fetch("http://localhost:8080/items")
      .then(res => res.json())
      .then(setItems);
  }, []);

  const addToCart = async (id: number) => {
    await fetch("http://localhost:8080/carts", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "Authorization": token
      },
      body: JSON.stringify({ itemID: id })
    });
    alert("Item added to cart");
  };

  const checkout = async () => {
    await fetch("http://localhost:8080/orders", {
      method: "POST",
      headers: { "Authorization": token }
    });
    alert("Order successful");
  };

  return (
    <div>
      <h2>Items</h2>
      {items.map(item => (
        <div key={item.ID}>
          {item.Name}
          <button onClick={() => addToCart(item.ID)}>Add</button>
        </div>
      ))}
      <br />
      <button onClick={checkout}>Checkout</button>
    </div>
  );
}
