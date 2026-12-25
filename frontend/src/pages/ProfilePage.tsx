import AuthCard from "../components/AuthCard";
import { useAuth } from "../auth/AuthContext";
import { MAX_DISPLAY_NAME, checkDisplayName, displayNameOrNull } from "../auth/validation";
import { getMe, updateMe } from "../api/users";
import { errorMessage, isLoggedOutError } from "../api/errorMessages";
import type { User } from "../api/types";
import { Alert, Box, Button, CircularProgress, Stack, TextField, Typography } from "@mui/material";

import React, { useEffect, useState } from "react";

/** Only reachable through RequireAuth, so a user is always logged in here. */
const ProfilePage: React.FC = () => {
    const { setUser, markLoggedOut } = useAuth();

    const [me, setMe] = useState<User | null>(null);
    const [loadError, setLoadError] = useState<string | null>(null);
    const [displayName, setDisplayName] = useState("");
    const [fieldError, setFieldError] = useState<string | null>(null);
    const [saveError, setSaveError] = useState<string | null>(null);
    const [saved, setSaved] = useState(false);
    const [saving, setSaving] = useState(false);

    // The stored session has no createdAt, so fetch the full profile here.
    useEffect(() => {
        const controller = new AbortController();
        getMe(controller.signal)
            .then((user) => {
                setMe(user);
                setDisplayName(user.displayName ?? "");
            })
            .catch((err: unknown) => {
                if (controller.signal.aborted) return;
                // The cookie expired while the app was open: RequireAuth will
                // see the new state and redirect to /login.
                if (isLoggedOutError(err)) markLoggedOut();
                else setLoadError(errorMessage(err));
            });
        return () => controller.abort();
    }, [markLoggedOut]);

    const handleSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
        e.preventDefault();
        setSaveError(null);
        setSaved(false);

        const problem = checkDisplayName(displayName);
        setFieldError(problem);
        if (problem) return;

        setSaving(true);
        try {
            const updated = await updateMe({ displayName: displayNameOrNull(displayName) });
            setMe(updated);
            setDisplayName(updated.displayName ?? "");
            setUser(updated); // so the header shows the new name straight away
            setSaved(true);
        } catch (err) {
            if (isLoggedOutError(err)) markLoggedOut();
            else setSaveError(errorMessage(err));
        } finally {
            setSaving(false);
        }
    };

    if (loadError) {
        return (
            <AuthCard title="Your profile">
                <Alert severity="error">{loadError}</Alert>
            </AuthCard>
        );
    }
    if (!me) {
        return (
            <AuthCard title="Your profile">
                <Box sx={{ display: "flex", justifyContent: "center" }}>
                    <CircularProgress />
                </Box>
            </AuthCard>
        );
    }

    const unchanged = displayNameOrNull(displayName) === me.displayName;

    return (
        <AuthCard title="Your profile">
            <Box component="form" onSubmit={handleSubmit} noValidate>
                <Stack spacing={2}>
                    <Typography variant="h6" component="p" sx={{ overflowWrap: "anywhere" }}>
                        {me.displayName ?? me.username}
                    </Typography>
                    <Typography color="textSecondary" sx={{ overflowWrap: "anywhere" }}>
                        {`@${me.username} · joined ${new Date(me.createdAt).toLocaleDateString()}`}
                    </Typography>
                    {saveError && <Alert severity="error">{saveError}</Alert>}
                    {saved && <Alert severity="success">{"Saved."}</Alert>}
                    <TextField
                        label="Display name"
                        value={displayName}
                        onChange={(e) => {
                            setDisplayName(e.target.value);
                            setSaved(false);
                        }}
                        error={!!fieldError}
                        helperText={
                            fieldError ?? `Leave empty to show your username. Up to ${MAX_DISPLAY_NAME} characters.`
                        }
                    />
                    <Button type="submit" variant="contained" disabled={saving || unchanged}>
                        {saving ? "Saving..." : "Save"}
                    </Button>
                </Stack>
            </Box>
        </AuthCard>
    );
};

export default ProfilePage;
