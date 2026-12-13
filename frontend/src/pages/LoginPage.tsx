import AuthCard from "../components/AuthCard";
import { useAuth } from "../auth/AuthContext";
import { useRedirectTarget } from "../auth/useRedirectTarget";
import { errorMessage } from "../api/errorMessages";
import { Alert, Box, Button, Stack, TextField, Typography } from "@mui/material";
import { Link, Navigate, useNavigate } from "react-router-dom";

import React, { useState } from "react";

const LoginPage: React.FC = () => {
    const auth = useAuth();
    const navigate = useNavigate();
    const target = useRedirectTarget();

    const [username, setUsername] = useState("");
    const [password, setPassword] = useState("");
    const [error, setError] = useState<string | null>(null);
    const [submitting, setSubmitting] = useState(false);

    // Already logged in (for example, opened /login in a new tab): skip the form.
    if (auth.status === "loggedIn") return <Navigate to={target} replace />;

    const handleSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
        e.preventDefault(); // stop the browser's own full-page form submit
        setError(null);
        setSubmitting(true);
        try {
            await auth.login({ username: username.trim(), password });
            navigate(target, { replace: true }); // replace: Back shouldn't return to the login form
        } catch (err) {
            // INVALID_CREDENTIALS is deliberately vague: the server never says
            // whether the username exists, so attackers can't probe for accounts.
            setError(errorMessage(err));
        } finally {
            setSubmitting(false);
        }
    };

    return (
        <AuthCard title="Log in">
            <Box component="form" onSubmit={handleSubmit} noValidate>
                <Stack spacing={2}>
                    {error && <Alert severity="error">{error}</Alert>}
                    <TextField
                        label="Username"
                        value={username}
                        onChange={(e) => setUsername(e.target.value)}
                        autoComplete="username"
                        autoFocus
                        required
                    />
                    <TextField
                        label="Password"
                        type="password"
                        value={password}
                        onChange={(e) => setPassword(e.target.value)}
                        autoComplete="current-password"
                        required
                    />
                    <Button
                        type="submit"
                        variant="contained"
                        disabled={submitting || username.trim() === "" || password === ""}
                    >
                        {submitting ? "Logging in..." : "Log in"}
                    </Button>
                    <Typography variant="body2">
                        {"No account yet? "}
                        <Link to="/register" state={{ from: target }}>
                            {"Sign up"}
                        </Link>
                    </Typography>
                </Stack>
            </Box>
        </AuthCard>
    );
};

export default LoginPage;
