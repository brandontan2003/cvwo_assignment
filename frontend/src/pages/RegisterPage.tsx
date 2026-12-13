import AuthCard from "../components/AuthCard";
import { useAuth } from "../auth/AuthContext";
import { useRedirectTarget } from "../auth/useRedirectTarget";
import {
    MAX_DISPLAY_NAME,
    MIN_PASSWORD,
    checkDisplayName,
    checkPassword,
    checkUsername,
    displayNameOrNull,
} from "../auth/validation";
import { isApiError } from "../api/client";
import { errorMessage } from "../api/errorMessages";
import { Alert, Box, Button, Stack, TextField, Typography } from "@mui/material";
import { Link, Navigate, useNavigate } from "react-router-dom";

import React, { useState } from "react";

type FieldErrors = {
    username?: string;
    displayName?: string;
    password?: string;
    confirm?: string;
};

const RegisterPage: React.FC = () => {
    const auth = useAuth();
    const navigate = useNavigate();
    const target = useRedirectTarget();

    const [username, setUsername] = useState("");
    const [displayName, setDisplayName] = useState("");
    const [password, setPassword] = useState("");
    const [confirm, setConfirm] = useState("");
    const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});
    const [formError, setFormError] = useState<string | null>(null);
    const [submitting, setSubmitting] = useState(false);

    if (auth.status === "loggedIn") return <Navigate to={target} replace />;

    const validate = (): FieldErrors => {
        const errors: FieldErrors = {};
        const u = checkUsername(username);
        const d = checkDisplayName(displayName);
        const p = checkPassword(password);
        if (u) errors.username = u;
        if (d) errors.displayName = d;
        if (p) errors.password = p;
        if (confirm !== password) errors.confirm = "Passwords don't match.";
        return errors;
    };

    const handleSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
        e.preventDefault();
        setFormError(null);

        const errors = validate();
        setFieldErrors(errors);
        if (Object.keys(errors).length > 0) return;

        setSubmitting(true);
        try {
            await auth.register({
                username: username.trim(),
                displayName: displayNameOrNull(displayName),
                password,
            });
            navigate(target, { replace: true });
        } catch (err) {
            // Put the error next to the field it belongs to when we know which one.
            if (isApiError(err) && err.code === "USERNAME_TAKEN") {
                setFieldErrors({ username: errorMessage(err) });
            } else {
                setFormError(errorMessage(err));
            }
        } finally {
            setSubmitting(false);
        }
    };

    return (
        <AuthCard title="Create an account">
            <Box component="form" onSubmit={handleSubmit} noValidate>
                <Stack spacing={2}>
                    {formError && <Alert severity="error">{formError}</Alert>}
                    <TextField
                        label="Username"
                        value={username}
                        onChange={(e) => setUsername(e.target.value)}
                        error={!!fieldErrors.username}
                        helperText={fieldErrors.username ?? "Letters, digits and underscores. Can't be changed later."}
                        autoComplete="username"
                        autoFocus
                        required
                    />
                    <TextField
                        label="Display name (optional)"
                        value={displayName}
                        onChange={(e) => setDisplayName(e.target.value)}
                        error={!!fieldErrors.displayName}
                        helperText={
                            fieldErrors.displayName ??
                            `Shown instead of your username. Up to ${MAX_DISPLAY_NAME} characters.`
                        }
                        autoComplete="nickname"
                    />
                    <TextField
                        label="Password"
                        type="password"
                        value={password}
                        onChange={(e) => setPassword(e.target.value)}
                        error={!!fieldErrors.password}
                        helperText={fieldErrors.password ?? `At least ${MIN_PASSWORD} characters.`}
                        autoComplete="new-password"
                        required
                    />
                    <TextField
                        label="Confirm password"
                        type="password"
                        value={confirm}
                        onChange={(e) => setConfirm(e.target.value)}
                        error={!!fieldErrors.confirm}
                        helperText={fieldErrors.confirm}
                        autoComplete="new-password"
                        required
                    />
                    <Button type="submit" variant="contained" disabled={submitting}>
                        {submitting ? "Creating account..." : "Sign up"}
                    </Button>
                    <Typography variant="body2">
                        {"Already have an account? "}
                        <Link to="/login" state={{ from: target }}>
                            {"Log in"}
                        </Link>
                    </Typography>
                </Stack>
            </Box>
        </AuthCard>
    );
};

export default RegisterPage;
