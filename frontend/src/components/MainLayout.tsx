import { Box, Button, Dialog, DialogActions, DialogTitle, Drawer, List, ListItemButton, ListItemIcon, ListItemText } from '@mui/material';
import LogoutIcon from '@mui/icons-material/Logout';
import DashboardIcon from '@mui/icons-material/Dashboard';
import CloudUploadIcon from '@mui/icons-material/CloudUpload';
import FolderIcon from '@mui/icons-material/Folder';
import { useNavigate, useLocation, Outlet } from 'react-router-dom';
import '../styles/mainlayout.scss';
import { useState } from 'react';

interface UploadFile {
  name: string;
  size: number;
  status: 'uploading' | 'done' | 'error' | 'partial';
  progress: number;
}
const MainLayout = () => {
  const navigate = useNavigate();
  const location = useLocation();

  const [files, setFiles] = useState<UploadFile[]>([]); // lifted state
  const [showLogoutModal, setShowLogoutModal] = useState(false);

  return (
    <Box className="dashboard-layout">
      {/* Sidebar */}
      <Drawer variant="permanent" className="sidebar">
        <Box className="sidebar-inner">
          <List>
            <ListItemButton selected={location.pathname === '/dashboard'} onClick={() => navigate('/dashboard')}>
              <ListItemIcon><DashboardIcon /></ListItemIcon>
              <ListItemText primary="Dashboard" />
            </ListItemButton>
            <ListItemButton selected={location.pathname === '/upload'} onClick={() => navigate('/upload')}>
              <ListItemIcon><CloudUploadIcon /></ListItemIcon>
              <ListItemText primary="Upload" />
            </ListItemButton>
            <ListItemButton selected={location.pathname === '/files'} onClick={() => navigate('/files')}>
              <ListItemIcon><FolderIcon /></ListItemIcon>
              <ListItemText primary="Files" />
            </ListItemButton>
          </List>
          <Box className="logout-section">
            <ListItemButton onClick={() => setShowLogoutModal(true)}>
              <ListItemIcon><LogoutIcon /></ListItemIcon>
              <ListItemText primary="Logout" />
            </ListItemButton>
          </Box>
        </Box>
      </Drawer>
      <Dialog open={showLogoutModal} onClose={() => setShowLogoutModal(false)} classes={{ paper: "logout-dialog" }}>
        <DialogTitle>Confirm Logout?</DialogTitle>
        <DialogActions>
          <Button
            onClick={() => {
              localStorage.removeItem("authToken");
              navigate("/login");
            }}
            color="error"
            variant="contained"
          >
            Logout
          </Button>
          <Button onClick={() => setShowLogoutModal(false)} color="inherit">
            Cancel
          </Button>
        </DialogActions>
      </Dialog>

      {/* Main Content */}
      <Box className="main-content">
        <Outlet context={{ files, setFiles }} /> {/* Pass via context */}
      </Box>
    </Box>
  );
};

export default MainLayout;
