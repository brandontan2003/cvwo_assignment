import { useAuth } from "../auth/AuthContext";
import { errorMessage } from "../api/errorMessages";
import { AppBar, Box, Button, Snackbar, Toolbar, Typography } from "@mui/material";
import { Link, useNavigate } from "react-router-dom";

import React, { useState } from "react";

const Header: React.FC = () => {
    const auth = useAuth();
    const navigate = useNavigate();
    const [logoutError, setLogoutError] = useState<string | null>(null);

    const handleLogout = async () => {
        try {
            await auth.logout();
            navigate("/login");
        } catch (err) {
            // Only the server can clear an httpOnly cookie. If logout failed we
            // are still logged in, so say so rather than pretend otherwise.
            setLogoutError(errorMessage(err));
        }
    };

    return (
        <AppBar position="static">
            <Toolbar>
                <Typography
                    variant="h6"
                    component={Link}
                    to="/"
                    sx={{ flexGrow: 1, textAlign: "left", color: "inherit", textDecoration: "none" }}
                >
                    {"CVWO Forum"}
                </Typography>

                {/* Render nothing while loading so the buttons don't flash Log in -> name. */}
                {auth.status === "loggedIn" && (
                    <Box sx={{ display: "flex", alignItems: "center", gap: 1 }}>
                        <Button color="inherit" component={Link} to="/profile" sx={{ textTransform: "none" }}>
                            {auth.user.displayName ?? auth.user.username}
                        </Button>
                        <Button color="inherit" variant="outlined" onClick={handleLogout}>
                            {"Log out"}
                        </Button>
                    </Box>
                )}
                {auth.status === "loggedOut" && (
                    <Box sx={{ display: "flex", gap: 1 }}>
                        <Button color="inherit" component={Link} to="/login">
                            {"Log in"}
                        </Button>
                        <Button color="inherit" variant="outlined" component={Link} to="/register">
                            {"Sign up"}
                        </Button>
                    </Box>
                )}
            </Toolbar>
            <Snackbar
                open={logoutError !== null}
                autoHideDuration={5000}
                onClose={() => setLogoutError(null)}
                message={logoutError}
            />
        </AppBar>
    );
};

export default Header;
