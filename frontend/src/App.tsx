import { useState } from "react";
import Endpoints from "./routes/endpoints";
import Events from "./routes/events";

type Tab = "endpoints" | "events";

function App() {
  const [tab, setTab] = useState<Tab>("endpoints");

  return (
    <div>
      <nav>
        <button onClick={() => setTab("endpoints")}>Endpoints</button>
        <button onClick={() => setTab("events")}>Events</button>
      </nav>
      {tab === "endpoints" && <Endpoints />}
      {tab === "events" && <Events />}
    </div>
  );
}

export default App;
