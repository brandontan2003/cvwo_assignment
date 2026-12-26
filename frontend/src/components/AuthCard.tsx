import { Box, Container, Paper, Typography } from "@mui/material";

import React from "react";

type Props = {
    title: string;
    children: React.ReactNode;
};

/** The centred card that login, register and profile share. */
const AuthCard: React.FC<Props> = ({ title, children }) => (
    <Container maxWidth="xs" sx={{ mt: 6 }}>
        <Paper sx={{ p: 4 }}>
            <Typography variant="h5" component="h1" gutterBottom>
                {title}
            </Typography>
            <Box>{children}</Box>
        </Paper>
    </Container>
);

export default AuthCard;
