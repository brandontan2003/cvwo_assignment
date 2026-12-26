import { useAuth } from "./AuthContext";
import { Box, CircularProgress } from "@mui/material";
import { Navigate, Outlet } from "react-router-dom";

import React from "react";

/**
 * Route guard: wrap protected routes in <Route element={<RequireAuth />}>.
 * Sends logged-out users to /login. Login always ends on the topic list, so the
 * page they were going to is not remembered.
 *
 * This is for user experience only. It is not security: anyone can edit the
 * JavaScript in their browser. The real check is the Go RequireAuth middleware.
 */
const RequireAuth: React.FC = () => {
    const auth = useAuth();

    if (auth.status === "loading") {
        return (
            <Box sx={{ display: "flex", justifyContent: "center", mt: 8 }}>
                <CircularProgress />
            </Box>
        );
    }
    if (auth.status === "loggedOut") {
        return <Navigate to="/login" replace />;
    }
    return <Outlet />;
};

export default RequireAuth;
