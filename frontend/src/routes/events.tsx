import { useState } from "react"
import { gql } from "@apollo/client/core"
import { useQuery } from "@apollo/client/react"

const GET_EVENTS = gql`
  query {
    events {
      id
      type
      status
      createdAt
      attempts {
        id
        status
        responseCode
        attemptNumber
      }
    }
  }
`

type Attempt = {
  id: string
  status: string
  responseCode: number
  attemptNumber: number
}

type Event = {
  id: string
  type: string
  status: string
  createdAt: string
  attempts: Attempt[]
}

export default function Events() {
  const [expandedId, setExpandedId] = useState<string | null>(null)

  const { data, loading, error } = useQuery<{ events: Event[] }>(GET_EVENTS)

  function toggleRow(id: string) {
    setExpandedId(expandedId === id ? null : id)
  }

  return (
    <div>
      <h2>Events</h2>

      {loading && <p>Loading...</p>}
      {error && <p>Error: {error.message}</p>}

      {data && (
        <table>
          <thead>
            <tr>
              <th>ID</th>
              <th>Type</th>
              <th>Status</th>
              <th>Created At</th>
            </tr>
          </thead>
          <tbody>
            {data.events.map((event) => (
              <>
                <tr key={event.id} onClick={() => toggleRow(event.id)} style={{ cursor: "pointer" }}>
                  <td>{event.id}</td>
                  <td>{event.type}</td>
                  <td>{event.status}</td>
                  <td>{event.createdAt}</td>
                </tr>
                {expandedId === event.id && (
                  <tr key={`${event.id}-attempts`}>
                    <td colSpan={4}>
                      {event.attempts.length === 0 ? (
                        <p>No attempts yet</p>
                      ) : (
                        <table>
                          <thead>
                            <tr>
                              <th>Attempt #</th>
                              <th>Status</th>
                              <th>Response Code</th>
                            </tr>
                          </thead>
                          <tbody>
                            {event.attempts.map((attempt) => (
                              <tr key={attempt.id}>
                                <td>{attempt.attemptNumber}</td>
                                <td>{attempt.status}</td>
                                <td>{attempt.responseCode}</td>
                              </tr>
                            ))}
                          </tbody>
                        </table>
                      )}
                    </td>
                  </tr>
                )}
              </>
            ))}
          </tbody>
        </table>
      )}
    </div>
  )
}
