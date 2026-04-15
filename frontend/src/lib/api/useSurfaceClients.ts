import { useMemo } from "react";
import { createSurfaceClients } from "./clients";
import { usePortalState } from "../../app/portalContext";

export function useSurfaceClients() {
  const { connectionProfile } = usePortalState();

  return useMemo(() => {
    if (!connectionProfile) {
      return null;
    }
    return createSurfaceClients(connectionProfile);
  }, [connectionProfile]);
}