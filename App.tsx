import React, { useState } from "react";
import Login from "./Login";
import Shop from "./Shop";

export default function App() {
  const [token, setToken] = useState<string>("");
  return token ? <Shop token={token} /> : <Login setToken={setToken} />;
}
