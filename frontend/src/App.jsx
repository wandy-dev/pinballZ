import {useState} from 'react';
import {useEffect} from 'react';
import logo from './assets/images/logo-universal.png';
import './App.css';
import {SetTablesDirectory,
        LaunchTable,
        ListVPXFiles} from "../wailsjs/go/main/App";
import TablePreview from "./components/TablePreview";

function App() {
  const [virtualTables, setVirtualTables] = useState([]);
  const [name, setName] = useState('');
  const [currentTable, setCurrentTable] = useState(0);

  const handleNext = () => {
    setCurrentTable((prevIndex) => {
      // If at the end, wrap to beginning (0)
      if (virtualTables.length === 0) return 0;
      return (prevIndex + 1) % virtualTables.length;
    });
  };

  const handlePrevious = () => {
    setCurrentTable((prevIndex) => {
      // If at the beginning, wrap to end
      if (virtualTables.length === 0) return 0;
      return (prevIndex - 1 + virtualTables.length) % virtualTables.length;
    });
  };

  const handleSelect = () => {
    LaunchTable(virtualTables[currentTable]);
  };

  useEffect(() => {
    const handleKeyDown = (event) => {
      // Left Shift key
      if (event.key === 'Shift' && event.location === 1) {
        handlePrevious();
      }
      // Right Shift key
      else if (event.key === 'Shift' && event.location === 2) {
        handleNext();
      }

      else if (event.key === '1') {
        handleSelect();
      }
    };

    // Add event listener
    window.addEventListener('keydown', handleKeyDown);

    // Cleanup function to remove event listener
    return () => {
      window.removeEventListener('keydown', handleKeyDown);
    };
  }, [currentTable, virtualTables]);

  useEffect(() => {
    handleSetDirectory()
  },[])

  const handleSetDirectory = async () => {
    try {
      const directory = await SetTablesDirectory();
      if (directory) {
        const tables = await ListVPXFiles(directory)
        if (tables) {
          setVirtualTables(tables);
        }
      }
    } catch (error) {
      console.error('Error selecting directory:', error);
    }
  };

  return (
    <div id="App">
    <h1>{virtualTables[currentTable]}</h1>
    <button onClick={handleSetDirectory}>Choose Directory</button>
    </div>
  )
}

export default App
