import { useState } from "react";
import { gql } from "@apollo/client/core";
import { useMutation, useQuery } from "@apollo/client/react";

const GET_ENDPOINTS = gql`
  query {
    endpoints {
      id
      name
      url
      isActive
    }
  }
`;

const CREATE_ENDPOINT = gql`
  mutation CreateEndpoint($name: String!, $url: String!) {
    createEndpoint(name: $name, url: $url) {
      id
      name
      url
      isActive
    }
  }
`;

const DELETE_ENDPOINT = gql`
  mutation DeleteEndpoint($id: ID!) {
    deleteEndpoint(id: $id)
  }
`;

export default function Endpoints() {
  const [name, setName] = useState("");
  const [url, setUrl] = useState("");

  const { data, loading, error } = useQuery<{
    endpoints: { id: string; name: string; url: string; isActive: boolean }[];
  }>(GET_ENDPOINTS);

  const [createEndpoint] = useMutation(CREATE_ENDPOINT, {
    refetchQueries: [{ query: GET_ENDPOINTS }],
  });

  const [deleteEndpoint] = useMutation(DELETE_ENDPOINT, {
    refetchQueries: [{ query: GET_ENDPOINTS }],
  });

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!name || !url) return;
    createEndpoint({ variables: { name, url } });
    setName("");
    setUrl("");
  }

  return (
    <div>
      <h2>Endpoints</h2>

      <form onSubmit={handleSubmit}>
        <input
          placeholder="Name"
          value={name}
          onChange={(e) => setName(e.target.value)}
        />
        <input
          placeholder="URL"
          value={url}
          onChange={(e) => setUrl(e.target.value)}
        />
        <button type="submit">Add</button>
      </form>

      {loading && <p>Loading...</p>}
      {error && <p>Error: {error.message}</p>}

      {data && (
        <table>
          <thead>
            <tr>
              <th>Name</th>
              <th>URL</th>
              <th>Active</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {data.endpoints.map(
              (ep: {
                id: string;
                name: string;
                url: string;
                isActive: boolean;
              }) => (
                <tr key={ep.id}>
                  <td>{ep.name}</td>
                  <td>{ep.url}</td>
                  <td>{ep.isActive ? "Yes" : "No"}</td>
                  <td>
                    <button
                      onClick={() =>
                        deleteEndpoint({ variables: { id: ep.id } })
                      }
                    >
                      Delete
                    </button>
                  </td>
                </tr>
              ),
            )}
          </tbody>
        </table>
      )}
    </div>
  );
}
