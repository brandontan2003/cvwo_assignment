import Header from "./components/Header";
import AuthProvider from "./auth/AuthProvider";
import RequireAuth from "./auth/RequireAuth";
import Home from "./pages/Home";
import LoginPage from "./pages/LoginPage";
import RegisterPage from "./pages/RegisterPage";
import ProfilePage from "./pages/ProfilePage";
import BasicThreadView from "./pages/BasicThreadView";
import StyledThreadView from "./pages/StyledThreadView";
import React from "react";
import "./App.css";
import { BrowserRouter, Route, Routes } from "react-router-dom";
import { createTheme, ThemeProvider } from "@mui/material/styles";
import { blue, orange } from "@mui/material/colors";

const theme = createTheme({
    palette: {
        primary: blue,
        secondary: orange,
    },
});

const App: React.FC = () => {
    return (
        <div className="App">
            <ThemeProvider theme={theme}>
                <BrowserRouter>
                    {/* Inside BrowserRouter so auth code can use navigation hooks. */}
                    <AuthProvider>
                        <Header />
                        <Routes>
                            <Route path="/login" element={<LoginPage />} />
                            <Route path="/register" element={<RegisterPage />} />

                            {/* Logged-in users only. */}
                            <Route element={<RequireAuth />}>
                                <Route path="/profile" element={<ProfilePage />} />
                            </Route>

                            {/* Old CVWO sample pages: replace once the thread endpoints exist. */}
                            <Route path="/thread/1" element={<BasicThreadView />} />
                            <Route path="/thread/1/styled" element={<StyledThreadView />} />
                            <Route path="/" element={<Home />} />
                        </Routes>
                    </AuthProvider>
                </BrowserRouter>
            </ThemeProvider>
        </div>
    );
};

export default App;
