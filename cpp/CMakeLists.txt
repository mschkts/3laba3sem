cmake_minimum_required(VERSION 3.14)
project(LR3_CPP)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

# Enable testing
enable_testing()

# Include directories
include_directories(include)

# Source files
set(SOURCES
    src/Array.cpp
    src/SinglyLinkedList.cpp
    src/DoublyLinkedList.cpp
    src/Queue.cpp
    src/Stack.cpp
    src/HashTable.cpp
    src/BinaryTree.cpp
    src/LRUCache.cpp
    src/FullBinaryTree.cpp
    src/Set.cpp
    src/HashTableDouble.cpp
    src/HashTableCuckoo.cpp
)

# Main executable (optional, if needed)
add_executable(main src/main.cpp ${SOURCES})

# Google Test
include(FetchContent)
FetchContent_Declare(
  googletest
  URL https://github.com/google/googletest/archive/03597a01ee50ed33e9dfd640b249b4be3799d395.zip
)
# For Windows: Prevent overriding the parent project's compiler/linker settings
set(gtest_force_shared_crt ON CACHE BOOL "" FORCE)
FetchContent_MakeAvailable(googletest)

# Tests executable
add_executable(tests tests/test_main.cpp ${SOURCES})
target_link_libraries(tests gtest_main)

include(GoogleTest)
gtest_discover_tests(tests)

# Coverage flags
if(CMAKE_CXX_COMPILER_ID MATCHES "GNU|Clang")
    target_compile_options(tests PRIVATE --coverage -O0 -g)
    target_link_libraries(tests --coverage)
endif()
