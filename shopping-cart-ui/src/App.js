import React, { useState } from "react";
import Login from "./components/Login";
import ItemsList from "./components/ItemsList";
import "./App.css";

function App() {
  const [token, setToken] = useState(sessionStorage.getItem("token"));

  const handleLoginSuccess = (newToken) => {
    sessionStorage.setItem("token", newToken);
    setToken(newToken);
  };

  // ADD THIS LOGOUT FUNCTION
  const handleLogout = () => {
    sessionStorage.removeItem("token"); // Remove token from storage
    setToken(null); // Clear token from state
  };

  return (
    <div className="container">
      {!token ? (
        <Login onLoginSuccess={handleLoginSuccess} />
      ) : (
        // PASS THE LOGOUT FUNCTION AS A PROP HERE
        <ItemsList token={token} onLogout={handleLogout} />
      )}
    </div>
  );
}

export default App;
